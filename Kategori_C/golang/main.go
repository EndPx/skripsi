package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"kategoric/handler"
	"kategoric/models"
)

func main() {
	// Database connection configuration
	dbHost := getEnv("MYSQL_HOST", "localhost")
	dbPort := getEnv("MYSQL_PORT", "3307")
	dbUser := getEnv("MYSQL_USER", "root")
	dbPassword := getEnv("MYSQL_PASSWORD", "1")
	dbName := getEnv("MYSQL_DB_NAME", "skripsi")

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

	// Category C: MySQL Scenarios

	// Scenario 13: Simple Read (SELECT)
	r.GET("/items/:id", dbHandler.GetItem)

	// Scenario 14: Complex Read (JOIN)
	r.GET("/users/:id/items", dbHandler.GetUserWithItems)

	// Scenario 15: Simple Write (INSERT)
	r.POST("/items", dbHandler.CreateItem)

	// Scenario 16: Bulk Write (Transaction)
	r.POST("/logs/bulk", dbHandler.BulkLogs)

	// Scenario 17: UPDATE Operation
	r.PUT("/items/update-sql-batch", dbHandler.UpdateItemsBatch)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("MySQL server starting on http://0.0.0.0:%s", port)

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