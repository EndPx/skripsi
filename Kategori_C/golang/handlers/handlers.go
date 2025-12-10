package handler

import (
	"database/sql"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"kategoric/models"
)

type DatabaseHandler struct {
	dbService *models.DatabaseService
}

func NewDatabaseHandler(dbService *models.DatabaseService) *DatabaseHandler {
	return &DatabaseHandler{dbService: dbService}
}

func (h *DatabaseHandler) Ping(c *gin.Context) {
	response := h.dbService.Ping()
	c.JSON(http.StatusOK, response)
}

// Scenario 13: Simple Read (SELECT) - GET /items/{id}
func (h *DatabaseHandler) GetItem(c *gin.Context) {
	id := c.Param("id")

	item, err := h.dbService.GetItem(id)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Item not found",
				"id":    id,
			})
			return
		}
		log.Printf("Database error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Database error",
		})
		return
	}

	c.JSON(http.StatusOK, item)
}

// Scenario 14: Complex Read (JOIN) - GET /users/{id}/items
func (h *DatabaseHandler) GetUserWithItems(c *gin.Context) {
	userID := c.Param("id")

	userWithItems, err := h.dbService.GetUserWithItems(userID)
	if err != nil {
		if err.Error() == "user not found" {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "User not found",
				"id":    userID,
			})
			return
		}
		log.Printf("Database error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Database error",
		})
		return
	}

	c.JSON(http.StatusOK, userWithItems)
}

// Scenario 15: Simple Write (INSERT) - POST /items
func (h *DatabaseHandler) CreateItem(c *gin.Context) {
	var request models.CreateItemRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request body",
			"details": err.Error(),
		})
		return
	}

	item, err := h.dbService.CreateItem(request)
	if err != nil {
		log.Printf("Failed to create item: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create item",
		})
		return
	}

	c.JSON(http.StatusCreated, item)
}

// Scenario 16: Bulk Write (Transaction) - POST /logs/bulk
func (h *DatabaseHandler) BulkLogs(c *gin.Context) {
	var request models.BulkLogRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request body",
			"details": err.Error(),
		})
		return
	}

	response, err := h.dbService.BulkLogs(request)
	if err != nil {
		log.Printf("Failed to insert logs: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to insert logs",
		})
		return
	}

	c.JSON(http.StatusOK, response)
}

// Scenario 17: UPDATE Operation - PUT /items/update-sql-batch
func (h *DatabaseHandler) UpdateItemsBatch(c *gin.Context) {
	var request models.UpdateRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request body",
			"details": err.Error(),
		})
		return
	}

	response, err := h.dbService.UpdateItemsBatch(request)
	if err != nil {
		log.Printf("Failed to update items: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update items",
		})
		return
	}

	c.JSON(http.StatusOK, response)
}