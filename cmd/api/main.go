package main

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/pravinkanna/location-tracker/internal/auth"
	"github.com/pravinkanna/location-tracker/internal/collection"
	"github.com/pravinkanna/location-tracker/internal/location"
)

func main() {
	r := gin.Default()

	r.GET("/", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"status": "OK"})
	})

	// Public routes -- no auth required
	public := r.Group("/auth")
	{
		public.POST("/signup", auth.SignupHandler)
		public.POST("/signin", auth.SigninHandler)
	}

	// Private routes -- auth required
	collections := r.Group("/collections")
	collections.Use(auth.AuthMiddleware())
	{
		// Get all collections
		collections.GET("", collection.GetAllCollectionsHandler)

		// Create a collection
		collections.POST("", collection.CreateCollectionHandler)

		// Update a collection
		collections.PATCH("", collection.UpdateCollectionHandler)

		// Get all locations in a collection
		collections.GET("/:collectionId", location.GetAllLocationsInCollectionHandler)

		// Add a location to a collection
		collections.POST("/:collectionId", location.AddLocationToCollectionHandler)

		// Get a individual location in a collection
		collections.GET("/:collectionId/:locationId", location.GetLocationInCollectionHandler)

		// Update a individual location in a collection
		collections.PATCH("/:collectionId/:locationId", location.UpdateLocationInCollectionHandler)
	}

	err := r.Run(":8080")
	if err != nil {
		fmt.Println("server crashed:", err)
	}
}
