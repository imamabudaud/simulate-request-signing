package middleware

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

// TestAuthMiddleware is skipped in unit tests as it requires a real database connection
// In a real scenario, you would use a test database or mock the database calls
func TestAuthMiddleware(t *testing.T) {
	t.Skip("Skipping middleware test as it requires database connection")
}

func TestGetPartnerID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	c, _ := gin.CreateTestContext(httptest.NewRecorder())

	// Test with no partner ID set
	result := GetPartnerID(c)
	if result != "" {
		t.Errorf("Expected empty string, got '%s'", result)
	}

	// Test with partner ID set
	c.Set("partner_id", "test-partner-id")
	result = GetPartnerID(c)
	if result != "test-partner-id" {
		t.Errorf("Expected 'test-partner-id', got '%s'", result)
	}
}
