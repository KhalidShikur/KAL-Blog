package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/KhalidShikur/KAL-Blog/internal/config"
	"github.com/KhalidShikur/KAL-Blog/pkg/database"
	"github.com/gin-gonic/gin"
)

func main() {
	fmt.Println("Starting KAL Blog API ...")

	cfg := config.Load()

	if cfg.ENV == "production" {
		gin.SetMode(gin.ReleaseMode)
		log.Println("Running in Production mode ...")
	} else {
		gin.SetMode(gin.DebugMode)
		log.Println("Running in Debugging mode ...")
	}

	dbConfig := database.Config{
		Host:     cfg.DBHost,
		Port:     cfg.DBPort,
		User:     cfg.DBUser,
		Password: cfg.DBPassword,
		Name:     cfg.DBName,
		SSLMode:  cfg.DBSSLMode,
	}

	db, err := database.NewDB(dbConfig)
	if err != nil {
		log.Fatalf("❌ Failed to connect to database: %v", err)
	}
	defer db.Close()

	if err := db.HealthCheck(); err != nil {
		log.Printf("⚠️ Database health check: %v", err)
	} else {
		log.Println("✅ Database health check passed")
	}

	router := gin.Default()

	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	router.GET("/health", func(c *gin.Context) {
		if err := db.HealthCheck(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"status":  "unhealthy",
				"message": "Database connection failed!",
				"error":   err.Error(),
			})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"status":    "healthy",
			"message":   "KAL Blog API running",
			"timestamp": "now",
		})
	})

	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Welcome to KAL Blog API",
			"version": "1.0.0",
			"endpoints": map[string]string{
				"health": "/health",
				"docs":   "/docs",
			},
		})
	})

	log.Printf("🌍 Server starting on http://localhost:%s", cfg.ServerPort)
	log.Println("📚 Available endpoints:")
	log.Println("   GET /health - Health check")
	log.Println("   GET /       - API information")

	fmt.Println("Server running on port 8080")
	if err := router.Run(":" + cfg.ServerPort); err != nil {
		log.Fatalf("❌ Failed to start server: %v", err)
	}
}
