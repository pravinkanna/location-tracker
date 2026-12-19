package main

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.GET("/", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"status": "OK"})
	})

	r.POST("/auth/signup", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"status": "under construction"})
	})

	r.POST("/auth/signin", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"status": "under construction"})
	})

	// Get all collections
	r.GET("/collections", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"status": "under construction"})
	})

	// Create a collection
	r.POST("/collections", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"status": "under construction"})
	})

	// Update a collection
	r.PATCH("/collections", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"status": "under construction"})
	})

	// Get all locations in a collection
	r.GET("/collections/:collectionId/locations", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"status": "under construction"})
	})

	// Add a location to a collection
	r.POST("/collections/:collectionId/locations", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"status": "under construction"})
	})

	// Get a individual location in a collection
	r.GET("/collections/:collectionId/locations/:locationId", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"status": "under construction"})
	})

	// Update a individual location in a collection
	r.PATCH("/collections/:collectionId/locations/:locationId", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"status": "under construction"})
	})

	err := r.Run(":8080")
	if err != nil {
		fmt.Println("server crashed:", err)
	}
}
