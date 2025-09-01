package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"math/rand"
	"net/http"
	"sync"

	"substack-pki/openapi-dona/pkg/security"

	"github.com/gin-gonic/gin"
)

type AllowanceRequest struct {
	PhoneNumber string `json:"phoneNumber"`
}

type TopupRequest struct {
	PartnerReferenceNo string `json:"partnerReferenceNo"`
	CustomerNumber     string `json:"customerNumber"`
	Amount             struct {
		Value    float64 `json:"value"`
		Currency string  `json:"currency"`
	} `json:"amount"`
}

type Partner struct {
	PartnerID      string  `json:"partner_id"`
	DepositBalance float64 `json:"deposit_balance"`
	PublicKey      string  `json:"public_key"`
	PrivateKey     string  `json:"private_key"`
}

var (
	once       sync.Once
	partner    Partner
	partnerErr error
)

func getOrCreateKoperasiPartner() (Partner, error) {
	once.Do(func() {
		resp, err := http.Post(fmt.Sprintf("%s/v1.0/simulation/init-partner", donaUrl), "application/json", nil)
		if err != nil {
			partnerErr = err
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			partnerErr = fmt.Errorf("unexpected status: %d", resp.StatusCode)
			return
		}

		if err := json.NewDecoder(resp.Body).Decode(&partner); err != nil {
			partnerErr = err
			return
		}
	})
	return partner, partnerErr
}

func getAllowanceByGrade(grade int) float64 {
	switch grade {
	case 1:
		return 10000
	case 2:
		return 20000
	case 3:
		return 30000
	default:
		return 50000
	}
}

func (s *server) HandleAllowanceTransfer(c *gin.Context) {
	var req AllowanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	if req.PhoneNumber == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Phone number is required"})
		return
	}

	var member, err = s.memberRepository.GetByPhone(req.PhoneNumber)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	memberAllowance := getAllowanceByGrade(member.Grade)
	fmt.Printf("Phone number: %s\n", req.PhoneNumber)
	fmt.Printf("Grade %d and allowance: %f\n", member.Grade, memberAllowance)
	fmt.Println(member)

	// Step 1: Get or create a partner for koperasi
	fmt.Printf("Calling getOrCreateKoperasiPartner...\n")
	partner, err = getOrCreateKoperasiPartner()
	if err != nil {
		slog.Error("Failed to get/create partner", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}

	fmt.Printf("Partner obtained successfully: %+v\n", partner.PartnerID)

	// Step 2: Create topup request
	topupReq := TopupRequest{
		PartnerReferenceNo: fmt.Sprintf("KOP-%s", req.PhoneNumber),
		CustomerNumber:     req.PhoneNumber,
		Amount: struct {
			Value    float64 `json:"value"`
			Currency string  `json:"currency"`
		}{
			Value:    memberAllowance,
			Currency: "IDR",
		},
	}
	payloadBytes, _ := json.Marshal(topupReq)
	payloadStr := string(payloadBytes)

	// Step 3: Generate signature using the SDK
	signature, err := security.GenerateSignature(payloadStr, partner.PrivateKey)
	if err != nil {
		slog.Error("Failed to generate signature", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}

	fmt.Printf("Request payload: %s\n", payloadStr)
	fmt.Printf("X-SIGNATURE: %s\n", signature)
	fmt.Printf("X-PARTNER-ID: %s\n", partner.PartnerID)

	// Step 4: Send request to dona API
	client := &http.Client{}
	httpReq, err := http.NewRequest("POST", fmt.Sprintf("%s/v1.0/emoney/topup.htm", donaUrl), bytes.NewBuffer(payloadBytes))
	if err != nil {
		slog.Error("Failed to create request", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}

	httpReq.Header.Set("Content-Type", "application/json")
	if rand.Intn(100) < 10 {
		fmt.Printf("Simulate random invalid signature, adding one extra '!' char")
		httpReq.Header.Set("X-SIGNATURE", signature+"!")
	} else {
		httpReq.Header.Set("X-SIGNATURE", signature)
	}

	httpReq.Header.Set("X-PARTNER-ID", partner.PartnerID)

	topupResp, err := client.Do(httpReq)
	if err != nil {
		slog.Error("Failed to call dona API", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}
	defer topupResp.Body.Close()

	// Read and print the response body
	var responseBody map[string]any
	if err := json.NewDecoder(topupResp.Body).Decode(&responseBody); err == nil {
		fmt.Printf("Dona API response: %+v\n", responseBody)
	}

	if topupResp.StatusCode != http.StatusOK {
		c.JSON(topupResp.StatusCode, "unauthorized due to invalid signature")
		return
	}

	// update local balance
	partner.DepositBalance = partner.DepositBalance - memberAllowance

	c.Status(http.StatusOK)
}
