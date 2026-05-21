package middleware

import (
	"strings"

	"spreadsheet/api/internal/config"
	"spreadsheet/api/internal/pkg/code"
	"spreadsheet/api/internal/pkg/jwt"
	"spreadsheet/api/internal/pkg/response"

	"github.com/gin-gonic/gin"
)

const (
	UserIDKey = "userId"
)

func AuthMiddleware(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.Error(c, 401, code.CodeTokenInvalid, "missing authorization header")
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			response.Error(c, 401, code.CodeTokenInvalid, "invalid authorization format")
			c.Abort()
			return
		}

		tokenString := parts[1]
		claims, err := jwt.ValidateToken(tokenString, cfg)
		if err != nil {
			response.Error(c, 401, code.CodeTokenInvalid, "invalid token")
			c.Abort()
			return
		}

		if claims.Type != "access" {
			response.Error(c, 401, code.CodeTokenInvalid, "token type must be access")
			c.Abort()
			return
		}

		c.Set(UserIDKey, claims.UserID)
		c.Next()
	}
}

func GetUserID(c *gin.Context) string {
	userID, _ := c.Get(UserIDKey)
	if id, ok := userID.(string); ok {
		return id
	}
	return ""
}
