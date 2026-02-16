package router

import (
	"math-platform/internal/app"
	"math-platform/internal/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRouter(a *app.App) *gin.Engine {
	r := gin.Default()

	r.Use(middleware.RequestIDMiddleware())
	// r.Use(middleware.CORSMiddleware()) //потом

	api := r.Group("/api/v1")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/verify-email", a.UserHandler.VerifyEmail)
			auth.POST("/register", a.UserHandler.RegisterStart)
			auth.POST("/login", a.UserHandler.Login)
		}

		users := api.Group("/users")
		users.Use(middleware.AuthMiddleware(a.JWTValidator))
		{
			users.GET("/me", a.UserHandler.GetMe)
		}

	}

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	return r
}
