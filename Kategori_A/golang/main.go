package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"routing/handler"
	"routing/middleware"
)

func main() {
	// Create uploads directory
	os.MkdirAll("uploads", 0755)

	// Initialize Gin router
	r := gin.Default()

	// === KATEGORI_A: Routing & Web Handling (No Database) ===

	// Scenario 1: Simple GET Request
	r.GET("/ping", handler.Ping())

	// Scenario 2: GET with Path Parameter
	r.GET("/echo/:param", handler.Echo())

	// Scenario 3: GET with Query Parameters
	r.GET("/products", handler.GetProducts())

	// Scenario 4: Simple POST with JSON Body
	r.POST("/simple-post", handler.PostJSON())

	// Scenario 5: Large POST with JSON Body
	r.POST("/large-post", handler.PostJSON())

	// Scenario 6: Middleware Processing
	r.GET("/protected", middleware.AuthRequired(), handler.Protected())

	// Scenario 7: File Upload (Multipart)
	r.POST("/upload", handler.Upload())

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