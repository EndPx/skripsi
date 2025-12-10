package handler

import (
	"net/http"
	"postgresql/models"

	"github.com/gin-gonic/gin"
)

type DatabaseHandler struct {
	dbService *models.DatabaseService
}

func NewDatabaseHandler(dbService *models.DatabaseService) *DatabaseHandler {
	return &DatabaseHandler{
		dbService: dbService,
	}
}

func (h *DatabaseHandler) Ping(c *gin.Context) {
	response := h.dbService.Ping()
	c.JSON(http.StatusOK, response)
}

func (h *DatabaseHandler) GetItem(c *gin.Context) {
	id := c.Param("id")

	item, err := h.dbService.GetItem(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Item not found"})
		return
	}

	c.JSON(http.StatusOK, item)
}

// Scenario 9: Complex Read (JOIN) - GET /users/{id}/items
func (h *DatabaseHandler) GetUserWithItems(c *gin.Context) {
	userID := c.Param("id")

	userItems, err := h.dbService.GetUserWithItems(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User or items not found"})
		return
	}

	c.JSON(http.StatusOK, userItems)
}

// Scenario 10: Simple Write (INSERT) - POST /items
func (h *DatabaseHandler) CreateItem(c *gin.Context) {
	var request models.CreateItemRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	item, err := h.dbService.CreateItem(request)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create item"})
		return
	}

	c.JSON(http.StatusCreated, item)
}

// Scenario 11: Bulk Write (Transaction) - POST /logs/bulk
func (h *DatabaseHandler) BulkLogs(c *gin.Context) {
	var request models.BulkLogRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response, err := h.dbService.BulkLogs(request)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to insert bulk logs"})
		return
	}

	c.JSON(http.StatusCreated, response)
}

// Scenario 12: UPDATE Operation - PUT /items/update-sql-batch
func (h *DatabaseHandler) UpdateItemsBatch(c *gin.Context) {
	var request models.UpdateRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response, err := h.dbService.UpdateItemsBatch(request)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update items"})
		return
	}

	c.JSON(http.StatusOK, response)
}