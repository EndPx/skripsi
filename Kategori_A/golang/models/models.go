package models

import "time"

type Product struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Price       float64 `json:"price"`
	Category    string  `json:"category"`
	InStock     bool    `json:"in_stock"`
	Description string  `json:"description"`
}

type TaskDetails struct {
	HoursSpent           int      `json:"hoursSpent"`
	TechnologiesUsed    []string `json:"technologiesUsed"`
	ExpectedCompletion  string   `json:"expectedCompletion"`
	CompletionDate       string   `json:"completionDate"`
}

type PingResponse struct {
	Message  string `json:"message"`
	Timestamp time.Time `json:"timestamp"`
	Status   string `json:"status"`
}

type EchoResponse struct {
	Echo     string `json:"echo"`
	Received bool   `json:"received"`
	Length   int    `json:"length"`
}

type ProductsResponse struct {
	Products   []Product   `json:"products"`
	Pagination Pagination `json:"pagination"`
	Filters    Filters     `json:"filters"`
}

type Pagination struct {
	Page  int `json:"page"`
	Limit int `json:"limit"`
	Total int `json:"total"`
}

type Filters struct {
	Category  string  `json:"category"`
	MinPrice  float64 `json:"min_price"`
	MaxPrice  float64 `json:"max_price"`
	SortBy    string  `json:"sort_by"`
}

type PostJSONResponse struct {
	Success    bool         `json:"success"`
	Received   interface{}  `json:"received"`
}

type ProtectedResponse struct {
	Message   string      `json:"message"`
	User      interface{} `json:"user"`
	Timestamp time.Time      `json:"timestamp"`
}

type UploadResponse struct {
	Success     bool   `json:"success"`
	Filename    string `json:"filename"`
	Size        int64  `json:"size"`
	ContentType string `json:"content_type"`
	SavedAt     string `json:"saved_at"`
	Timestamp   time.Time `json:"timestamp"`
}

// Helper functions for generating mock data
func GenerateProducts(limit int, category string) []Product {
	products := make([]Product, limit)
	for i := 0; i < limit; i++ {
		products[i] = Product{
			ID:          i + 1,
			Name:        "Product " + string(rune(i+32)),
			Price:       10.0 + float64(i)*5.5,
			Category:    category,
			InStock:     i%2 == 0,
			Description: "Description for product " + string(rune(i+32)),
		}
	}
	return products
}