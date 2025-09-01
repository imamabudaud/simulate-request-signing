package service

import (
	"log/slog"
	"net/http"
	"substack-pki/openapi-dona/pkg/httputil"
	"substack-pki/openapi-dona/pkg/security"

	"github.com/gin-gonic/gin"
)

func (s *server) HandleValidateSignature(c *gin.Context) {
	// Get headers
	partnerID := c.GetHeader("X-PARTNER-ID")
	signature := c.GetHeader("X-SIGNATURE")

	if partnerID == "" || signature == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Missing required headers: X-PARTNER-ID, X-SIGNATURE"})
		return
	}

	// Read payload from request body
	payload, err := httputil.ReadBody(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body: " + err.Error()})
		return
	}

	if payload == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Request body cannot be empty"})
		return
	}

	// Get partner from database to retrieve public key
	partner, err := s.partnerRepo.GetByID(partnerID)
	if err != nil {
		slog.Error("Failed to get partner", "error", err, "partner_id", partnerID)
		c.JSON(http.StatusNotFound, gin.H{"error": "Partner not found"})
		return
	}

	// Validate signature using partner's public key
	isValid := security.VerifySignature(payload, signature, partner.PublicKey)
	c.JSON(http.StatusOK, gin.H{"valid": isValid})
}
