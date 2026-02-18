package middleware

import (
	"high-five-be/foundation/http"
	"high-five-be/internal/auth/domain/service"
	"strings"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware(tokenGenerator service.TokenGenerator) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" {
			http.Unauthorized(c, "authorization header required")
			c.Abort()
			return
		}

		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			http.Unauthorized(c, "invalid authorization format")
			c.Abort()
			return
		}

		userID, err := tokenGenerator.Validate(parts[1])
		if err != nil {
			http.Unauthorized(c, "invalid or expired token")
			c.Abort()
			return
		}

		c.Set(http.UserIDKey, userID)
		c.Next()
	}
}
