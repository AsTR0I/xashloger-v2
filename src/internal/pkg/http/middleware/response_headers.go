package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
)

// ResponseHeaders sets provided headers for every HTTP response.
// Headers are applied before handler execution to also cover error responses.
func ResponseHeaders(headers map[string]string) gin.HandlerFunc {
	// Normalize once to avoid doing it for every request.
	normalized := make(map[string]string, len(headers))
	for k, v := range headers {
		key := strings.TrimSpace(k)
		if key == "" {
			continue
		}
		normalized[key] = v
	}

	return func(c *gin.Context) {
		for k, v := range normalized {
			c.Writer.Header().Set(k, v)
		}
		c.Next()
	}
}

