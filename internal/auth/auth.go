package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Auth Middleware to protect routes that require authentication
func AuthMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.Next()
	}
}

// Route Handlers
func SignupHandler(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"status": "under construction"})
}

func SigninHandler(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"status": "under construction"})
}
