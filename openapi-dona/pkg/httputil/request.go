package httputil

import (
	"bytes"
	"github.com/gin-gonic/gin"
	"io"
)

func ReadBody(c *gin.Context) (string, error) {
	bodyBytes, err := c.GetRawData()
	if err != nil {
		return "", err
	}

	// refill the c.Request.Body stream
	c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
	return string(bodyBytes), nil
}
