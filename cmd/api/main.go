package main

import (
	"context"
	"database/sql"
	"log/slog"
	"net/http"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"
	_ "github.com/mattn/go-sqlite3"
	"github.com/pravinkanna/location-tracker/internal/auth"
	"github.com/pravinkanna/location-tracker/internal/collection"
	"github.com/pravinkanna/location-tracker/internal/location"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Configure WAL mode, busy timeout, and foreign keys directly in the DSN.
	dsn := "file:location-tracker.db?_journal_mode=WAL&_busy_timeout=5000&_foreign_keys=on&_synchronous=NORMAL"
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		slog.Error("open sqlite", slog.Any("err", err))
	}
	defer db.Close()

	// SQLite permits one writer at a time; capping open connections avoids SQLITE_BUSY races.
	db.SetMaxOpenConns(1)

	if err := db.PingContext(ctx); err != nil {
		slog.Error("ping sqlite", slog.Any("err", err))
	}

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

	err = r.Run(":8080")
	if err != nil {
		slog.Error("server crashed:", slog.Any("error", err))
	}
}
