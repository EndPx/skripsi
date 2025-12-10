package handler

import (
	"time"
	"net/http"
	"path/filepath"
	"strconv"

	"github.com/gin-gonic/gin"
	"routing/models"
)

func Ping() gin.HandlerFunc {
	return func(c *gin.Context) {
		response := models.PingResponse{
			Message:   "pong",
			Timestamp: time.Now(),
			Status:    "ok",
		}
		c.JSON(http.StatusOK, response)
	}
}

func Echo() gin.HandlerFunc {
	return func(c *gin.Context) {
		param := c.Param("param")
		response := models.EchoResponse{
			Echo:     param,
			Received: true,
			Length:   len(param),
		}
		c.JSON(http.StatusOK, response)
	}
}

func GetProducts() gin.HandlerFunc {
	return func(c *gin.Context) {
		category := c.Query("category")
		minPriceStr := c.Query("min_price")
		maxPriceStr := c.Query("max_price")
		sortBy := c.DefaultQuery("sort_by", "name")
		pageStr := c.DefaultQuery("page", "1")
		limitStr := c.DefaultQuery("limit", "10")

		minPrice, _ := strconv.ParseFloat(minPriceStr, 64)
		maxPrice, _ := strconv.ParseFloat(maxPriceStr, 64)
		page, _ := strconv.Atoi(pageStr)
		limit, _ := strconv.Atoi(limitStr)

		products := models.GenerateProducts(limit, category)

		response := models.ProductsResponse{
			Products: products,
			Pagination: models.Pagination{
				Page:  page,
				Limit: limit,
				Total: 100,
			},
			Filters: models.Filters{
				Category: category,
				MinPrice: minPrice,
				MaxPrice: maxPrice,
				SortBy:   sortBy,
			},
		}

		c.JSON(http.StatusOK, response)
	}
}

func PostJSON() gin.HandlerFunc {
	return func(c *gin.Context) {
		var jsonData interface{}
		if err := c.ShouldBindJSON(&jsonData); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "Invalid request body",
				"details": err.Error(),
			})
			return
		}

		response := models.PostJSONResponse{
			Success:     true,
			Received:    jsonData,
		}

		c.JSON(http.StatusOK, response)
	}
}

func Protected() gin.HandlerFunc {
	return func(c *gin.Context) {
		user := map[string]interface{}{
			"id":   1,
			"name": "Test User",
			"role": "admin",
		}

		response := models.ProtectedResponse{
			Message:   "You have access to protected resource",
			User:      user,
			Timestamp: time.Now(),
		}

		c.JSON(http.StatusOK, response)
	}
}

func Upload() gin.HandlerFunc {
 return func(c *gin.Context) {
   // 1. Dapatkan header file dari form-data "file"
   header, err := c.FormFile("file") // Gunakan c.FormFile, bukan c.Request.FormFile
   if err != nil {
       c.JSON(http.StatusBadRequest, gin.H{
           "error":   "No file uploaded",
           "details": err.Error(),
       })
       return
   }

   // 2. Tentukan path tujuan
   dst := filepath.Join("uploads", header.Filename)

   // 3. Simpan file langsung ke disk
   if err := c.SaveUploadedFile(header, dst); err != nil {
       c.JSON(http.StatusInternalServerError, gin.H{
           "error":   "Could not save file",
           "details": err.Error(),
       })
       return
   }

   // 4. Buat response
   response := models.UploadResponse{
       Success:     true,
       Filename:    header.Filename,
       Size:        header.Size,
       ContentType: header.Header.Get("Content-Type"),
       SavedAt:     dst,
       Timestamp:  time.Now(),
   }

   c.JSON(http.StatusOK, response)
 }
}