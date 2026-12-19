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

	r.GET("/geo-locations", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"status": "under construction"})
	})

	r.POST("/geo-locations", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"status": "under construction"})
	})

	err := r.Run(":8080")
	if err != nil {
		fmt.Println("server crashed:", err)
	}
}
