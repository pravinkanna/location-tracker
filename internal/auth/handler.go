package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func SignupHandler(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"status": "under construction"})
}

func SigninHandler(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"status": "under construction"})
}
