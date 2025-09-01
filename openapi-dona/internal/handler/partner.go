package service

import (
	"github.com/gin-gonic/gin"
	"log/slog"
	"net/http"
	"substack-pki/openapi-dona/pkg/keys"
)

func (s *server) HandleInitPartner(c *gin.Context) {
	keyPair, err := keys.GenerateRSAKeyPair()
	if err != nil {
		slog.Error("Failed to generate key pair", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate key pair"})
		return
	}

	response, err := s.partnerRepo.Create(1000000, keyPair.PublicKeyPEM, keyPair.PrivateKeyPEM)
	if err != nil {
		slog.Error("Failed to create partner", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create partner"})
		return
	}

	c.JSON(http.StatusOK, response)
}
