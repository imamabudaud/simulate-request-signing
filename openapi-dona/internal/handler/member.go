package service

import (
	"errors"
	"net/http"
	"strings"
	"substack-pki/openapi-dona/internal/repository"

	"github.com/gin-gonic/gin"
)

type InitMemberRequest struct {
	PhoneNumber string  `json:"phoneNumber"`
	Balance     float64 `json:"balance"`
}

func (s *server) HandleInitMember(c *gin.Context) {
	var req InitMemberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	if req.PhoneNumber == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Phone number is required"})
		return
	}

	parsedPhoneNumber := parsePhoneNumber(req.PhoneNumber)
	response, err := s.memberRepo.Create(parsedPhoneNumber, req.Balance)
	if err != nil {
		if errors.Is(err, repository.ErrMemberAlreadyExists) {
			c.JSON(http.StatusConflict, gin.H{"error": "Member already exists"})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create member"})
		return
	}

	c.JSON(http.StatusOK, response)
}

func (s *server) HandleDetailMember(c *gin.Context) {
	phoneNumber := c.Param("phone")
	if phoneNumber == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Phone number is required"})
		return
	}

	parsedPhoneNumber := parsePhoneNumber(phoneNumber)
	member, err := s.memberRepo.GetByPhone(parsedPhoneNumber)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, member)
}

func parsePhoneNumber(phoneNumber string) string {
	phoneNumber = strings.TrimPrefix(phoneNumber, "+")
	phoneNumber = strings.TrimPrefix(phoneNumber, "0")

	if strings.HasPrefix(phoneNumber, "62") {
		return phoneNumber
	}

	return "62" + phoneNumber
}
