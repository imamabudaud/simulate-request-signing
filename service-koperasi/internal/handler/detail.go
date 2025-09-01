package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
)

type DetailRequest struct {
	PhoneNumber string `json:"phoneNumber"`
}

type DonaMember struct {
	ID          string `json:"id"`
	PhoneNumber string `json:"phoneNumber"`
	Balance     int    `json:"balance"`
}

func (s *server) HandleMemberDetail(c *gin.Context) {
	phoneNumber := c.Param("phone")
	if phoneNumber == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Phone number is required"})
		return
	}

	member, err := getMemberFromDonaAPI(phoneNumber)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to get member details: %v", err)})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    member,
	})
}

func getMemberFromDonaAPI(phoneNumber string) (*DonaMember, error) {
	// Call dona-api to get specific member by phone number
	url := fmt.Sprintf("%s/v1.0/simulation/members/%s", donaUrl, phoneNumber)
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to call dona-api: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("member with phone number %s not found", phoneNumber)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("dona-api returned status: %d", resp.StatusCode)
	}

	// Read response body
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Parse response
	var member DonaMember
	if err := json.Unmarshal(bodyBytes, &member); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &member, nil
}
