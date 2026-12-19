package location

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetAllLocationsInCollectionHandler(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"status": "under construction"})
}

func AddLocationToCollectionHandler(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"status": "under construction"})
}

func GetLocationInCollectionHandler(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"status": "under construction"})
}

func UpdateLocationInCollectionHandler(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"status": "under construction"})
}
