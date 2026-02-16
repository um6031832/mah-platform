package middleware

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		reqID := c.GetHeader("X-Request-ID")
		if reqID == "" {
			reqID = uuid.NewString()
		}
		c.Header("X-Request-ID", reqID)

		ctx := context.WithValue(c.Request.Context(), "request_id", reqID)
		ctx = context.WithValue(ctx, "client_ip", c.ClientIP())

		c.Request = c.Request.WithContext(ctx)

		c.Next()
	}
}
