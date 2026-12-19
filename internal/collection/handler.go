package collection

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetAllCollectionsHandler(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"status": "under construction"})
}

func CreateCollectionHandler(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"status": "under construction"})
}

func UpdateCollectionHandler(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"status": "under construction"})
}
