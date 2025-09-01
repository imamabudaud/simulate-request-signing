package middleware

import (
	"database/sql"
	"fmt"
	"net/http"
	"substack-pki/openapi-dona/pkg/httputil"
	"substack-pki/openapi-dona/pkg/security"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		payloadStr, err := httputil.ReadBody(c)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body: " + err.Error()})
			c.Abort()
			return
		}

		partnerID := c.GetHeader("X-PARTNER-ID")
		signature := c.GetHeader("X-SIGNATURE")

		fmt.Println("=== Signature validation ===")
		fmt.Println("--payload--")
		fmt.Println(payloadStr)
		fmt.Println("--partner-id--")
		fmt.Println(partnerID)
		fmt.Println("--signature--")
		fmt.Println(signature)
		fmt.Println("=== Signature validation ===")

		if partnerID == "" || signature == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Missing required headers"})
			c.Abort()
			return
		}

		c.Set("partner_id", partnerID)

		if !validateSignature(payloadStr, signature, partnerID, db) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid signature"})
			c.Abort()
			return
		}

		c.Next()
	}
}

func validateSignature(payload, signature, partnerID string, db *sql.DB) bool {
	var publicKey string
	err := db.QueryRow("SELECT public_key FROM dona_partners WHERE partner_id = $1", partnerID).Scan(&publicKey)
	if err != nil {
		return false
	}

	return security.VerifySignature(payload, signature, publicKey)
}

func GetPartnerID(c *gin.Context) string {
	if partnerID, exists := c.Get("partner_id"); exists {
		if partnerIDStr, ok := partnerID.(string); ok {
			return partnerIDStr
		}
	}
	return ""
}
