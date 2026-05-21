package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"

	sharedip "github.com/lazutotchkin/CocobriMVNOProxy/internal/shared/ip"
)

func IPWhitelist(allowed []string) gin.HandlerFunc {
	return func(c *gin.Context) {
		clientIP := c.ClientIP()

		if !sharedip.IsAllowed(clientIP, allowed) {
			c.AbortWithStatusJSON(
				http.StatusForbidden,
				gin.H{"error": "ip forbidden"},
			)
			return
		}

		c.Next()
	}
}
