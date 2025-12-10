package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"postgresql/handler"
	"postgresql/models"
)

func main() {
	// Database connection configuration
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5433")
	dbUser := getEnv("DB_USER", "postgres")
	dbPassword := getEnv("DB_PASSWORD", "1")
	dbName := getEnv("DB_NAME", "skripsi")

	// Initialize database service
	dbService, err := models.NewDatabaseService(dbHost, dbPort, dbUser, dbPassword, dbName)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer dbService.Close()

	// Initialize Gin router
	r := gin.Default()

	// Initialize handlers
	dbHandler := handler.NewDatabaseHandler(dbService)

	// Health check endpoint
	r.GET("/ping", dbHandler.Ping)

	// Category B: PostgreSQL Scenarios

	// Scenario 8: Simple Read (SELECT)
	r.GET("/items/:id", dbHandler.GetItem)

	// Scenario 9: Complex Read (JOIN)
	r.GET("/users/:id/items", dbHandler.GetUserWithItems)

	// Scenario 10: Simple Write (INSERT)
	r.POST("/items", dbHandler.CreateItem)

	// Scenario 11: Bulk Write (Transaction)
	r.POST("/logs/bulk", dbHandler.BulkLogs)

	// Scenario 12: UPDATE Operation
	r.PUT("/items/update-sql-batch", dbHandler.UpdateItemsBatch)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}


	log.Printf("server starting on port %s...", port)

	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}