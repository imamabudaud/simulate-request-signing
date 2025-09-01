package middleware

import (
	"bytes"
	"fmt"
	"github.com/gin-gonic/gin"
	"io"
)

func PayloadLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		// --- Capture Request Body ---
		bodyBytes, _ := io.ReadAll(c.Request.Body)
		requestBody := string(bodyBytes)

		// Restore the io.ReadCloser to its original state
		c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

		// --- Capture Response Body ---
		// Replace writer with a custom writer
		blw := &payloadLogger{body: bytes.NewBufferString(""), ResponseWriter: c.Writer}
		c.Writer = blw

		// Process request
		c.Next()

		// Log request and response
		fmt.Printf("[REQUEST] %s %s\n%s\n", c.Request.Method, c.Request.URL, requestBody)
		fmt.Printf("[RESPONSE] Status: %d\n%s\n", c.Writer.Status(), blw.body.String())
	}
}

type payloadLogger struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w payloadLogger) Write(b []byte) (int, error) {
	w.body.Write(b)                  // capture response
	return w.ResponseWriter.Write(b) // write response back to client
}
