package service

import (
	"errors"
	"log/slog"
	"net/http"
	"substack-pki/openapi-dona/internal/repository"
	"substack-pki/openapi-dona/pkg/middleware"

	"github.com/gin-gonic/gin"
)

type TopupResponse struct {
	ResponseCode string `json:"responseCode"`
	Message      string `json:"message"`
}

func (s *server) HandleTopup(c *gin.Context) {
	partnerID := middleware.GetPartnerID(c)

	var req repository.TopupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body: " + err.Error()})
		return
	}

	if err := req.Validate(); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := s.topupRepo.Process(&req, partnerID); err != nil {
		slog.Error("Failed to process topup", "error", err)
		if errors.Is(err, repository.ErrInsufficientBalance) {
			response := TopupResponse{
				ResponseCode: "4033814",
				Message:      "Insufficient deposit balance",
			}
			c.JSON(http.StatusUnprocessableEntity, response)
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}

	response := TopupResponse{
		ResponseCode: "2003800",
		Message:      "Success",
	}

	c.JSON(http.StatusOK, response)
}
