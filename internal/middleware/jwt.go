package middleware

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"math-platform/internal/apperrors"
	"math-platform/internal/logger"
	"math-platform/internal/utils"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware проверяет JWT токен
func AuthMiddleware(jwtValidator *utils.JWTValidator) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			logger.Slog(c, slog.LevelWarn, "missing authorization header")
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error": map[string]string{
					"code":    "UNAUTHORIZED",
					"message": "Authorization header required",
				},
			})
			c.Abort()
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			logger.Slog(c, slog.LevelWarn, "invalid authorization header format")
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error": map[string]string{
					"code":    "INVALID_TOKEN_FORMAT",
					"message": "Invalid authorization header format. Use: Bearer <token>",
				},
			})
			c.Abort()
			return
		}

		tokenString := parts[1]

		claims, err := jwtValidator.ValidateToken(tokenString)
		if err != nil {
			logger.Slog(c, slog.LevelWarn, "invalid token", "error", err)

			if errors.Is(err, apperrors.ErrTokenExpired) {
				c.JSON(http.StatusUnauthorized, gin.H{
					"success": false,
					"error": map[string]string{
						"code":    "TOKEN_EXPIRED",
						"message": "Token has expired",
					},
				})
				c.Abort()
				return
			}

			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error": map[string]string{
					"code":    "INVALID_TOKEN",
					"message": "Invalid token",
				},
			})
			c.Abort()
			return
		}

		c.Set("user_id", claims.UserID)

		c.Next()
	}
}
