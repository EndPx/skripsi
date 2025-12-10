package models

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	_ "github.com/go-sql-driver/mysql"
)

// MySQL Database Service for Category C
type DatabaseService struct {
	db *sql.DB
}

// NewDatabaseService creates a new MySQL database service
func NewDatabaseService(dbHost, dbPort, dbUser, dbPassword, dbName string) (*DatabaseService, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true",
		dbUser, dbPassword, dbHost, dbPort, dbName)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	log.Println("Successfully connected to MySQL database")
	return &DatabaseService{db: db}, nil
}

// Close closes the database connection
func (s *DatabaseService) Close() error {
	return s.db.Close()
}

// Ping returns a ping response
func (s *DatabaseService) Ping() PingResponse {
	return PingResponse{
		Message:   "pong",
		Timestamp: time.Now(),
		Database:  "MySQL",
		Status:    "connected",
	}
}

// Same models as PostgreSQL but for MySQL
type Item struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Price    float64 `json:"price"`
	Category string  `json:"category"`
	UserID   string  `json:"user_id"`
}

type User struct {
	ID       string `json:"id"`
	Username string `json:"username"`
}

type UserWithItems struct {
	User  User   `json:"user"`
	Items []Item `json:"items"`
	Count int    `json:"count"`
}

type CreateItemRequest struct {
	Name     string  `json:"name" binding:"required"`
	Price    float64 `json:"price" binding:"required"`
	Category string  `json:"category"`
	UserID   string  `json:"user_id" binding:"required"`
}

type Log struct {
	ID        int       `json:"id"`
	Level     string    `json:"level"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"created_at"`
}

type BulkLogRequest struct {
	Logs []LogEntry `json:"logs"`
}

type LogEntry struct {
	Level   string `json:"level"`
	Message string `json:"message"`
}

type UpdateRequest struct {
	WhereClause WhereClause `json:"where_clause" binding:"required"`
	SetClause   SetClause   `json:"set_clause" binding:"required"`
}

type WhereClause struct {
	Category string `json:"category" binding:"required"`
}

type SetClause struct {
	Price float64 `json:"price" binding:"required"`
}

type ItemResponse struct {
	Item  Item `json:"item"`
	Found bool `json:"found"`
}

type CreateItemResponse struct {
	Success   bool   `json:"success"`
	ItemID    string `json:"item_id"`
	Name      string `json:"name"`
	Price     float64 `json:"price"`
	CreatedAt string `json:"created_at"`
}

type BulkLogResponse struct {
	Success       bool   `json:"success"`
	InsertedCount int    `json:"inserted_count"`
	DurationMs    int64  `json:"duration_ms"`
	InsertedAt    string `json:"inserted_at"`
}

type UpdateItemsResponse struct {
	Success       bool   `json:"success"`
	RowsUpdated   int64  `json:"rows_updated"`
	WhereCategory string `json:"where_category"`
	NewPrice      float64 `json:"new_price"`
	DurationMs    int64  `json:"duration_ms"`
	UpdatedAt     string `json:"updated_at"`
}

type HealthResponse struct {
	Status   string `json:"status"`
	Database string `json:"database"`
	Type     string `json:"type"`
	Timestamp string `json:"timestamp"`
}

type PingResponse struct {
	Message   string    `json:"message"`
	Timestamp time.Time `json:"timestamp"`
	Database  string    `json:"database"`
	Status    string    `json:"status"`
}

// Scenario 13: Simple Read (SELECT) - GET /items/{id}
func (s *DatabaseService) GetItem(id string) (*Item, error) {
	var item Item
	err := s.db.QueryRow("SELECT id, name, price, category, user_id FROM items WHERE id = ?", id).
		Scan(&item.ID, &item.Name, &item.Price, &item.Category, &item.UserID)
	if err != nil {
		return nil, err
	}
	return &item, nil
}

// Scenario 14: Complex Read (JOIN) - GET /users/{id}/items
func (s *DatabaseService) GetUserWithItems(userID string) (*UserWithItems, error) {
	query := `
		SELECT
			u.id as user_id,
			u.username,
			i.id as item_id,
			i.name as item_name,
			i.price as item_price,
			i.category as item_category,
			i.user_id as item_user_id
		FROM users u
		LEFT JOIN items i ON u.id = i.user_id
		WHERE u.id = ?
		ORDER BY i.id
	`

	rows, err := s.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var user User
	var items []Item
	userFound := false

	for rows.Next() {
		var itemID sql.NullString
		var itemName sql.NullString
		var itemPrice sql.NullFloat64
		var itemCategory sql.NullString
		var itemUserID sql.NullString

		err := rows.Scan(
			&user.ID,
			&user.Username,
			&itemID,
			&itemName,
			&itemPrice,
			&itemCategory,
			&itemUserID,
		)
		if err != nil {
			return nil, err
		}

		// Mark user as found (we'll get user info from first row)
		if !userFound {
			userFound = true
		}

		// Add item if it exists (LEFT JOIN may produce NULL for items)
		if itemID.Valid {
			items = append(items, Item{
				ID:       itemID.String,
				Name:     itemName.String,
				Price:    itemPrice.Float64,
				Category: itemCategory.String,
				UserID:   itemUserID.String,
			})
		}
	}

	// Check if user was found
	if !userFound {
		return nil, fmt.Errorf("user not found")
	}

	return &UserWithItems{
		User:  user,
		Items: items,
		Count: len(items),
	}, nil
}

// Scenario 15: Simple Write (INSERT) - POST /items
func (s *DatabaseService) CreateItem(request CreateItemRequest) (*Item, error) {
	itemID := uuid.New().String()

	query := `INSERT INTO items (id, name, price, category, user_id) VALUES (?, ?, ?, ?, ?)`

	_, err := s.db.Exec(query, itemID, request.Name, request.Price, request.Category, request.UserID)
	if err != nil {
		return nil, err
	}

	return &Item{
		ID:       itemID,
		Name:     request.Name,
		Price:    request.Price,
		Category: request.Category,
		UserID:   request.UserID,
	}, nil
}

// Scenario 16: Bulk Write (Transaction) - POST /logs/bulk
func (s *DatabaseService) BulkLogs(request BulkLogRequest) (*BulkLogResponse, error) {
	startTime := time.Now()

	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	query := `INSERT INTO logs (level, message, created_at) VALUES (?, ?, ?)`

	for _, logEntry := range request.Logs {
		_, err := tx.Exec(query, logEntry.Level, logEntry.Message, time.Now())
		if err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	duration := time.Since(startTime)

	return &BulkLogResponse{
		Success:       true,
		InsertedCount: len(request.Logs),
		DurationMs:    duration.Milliseconds(),
		InsertedAt:    time.Now().Format(time.RFC3339),
	}, nil
}

// Scenario 17: UPDATE Operation - PUT /items/update-sql-batch
func (s *DatabaseService) UpdateItemsBatch(request UpdateRequest) (*UpdateItemsResponse, error) {
	startTime := time.Now()

	query := `UPDATE items SET price = ? WHERE category = ?`
	result, err := s.db.Exec(query, request.SetClause.Price, request.WhereClause.Category)
	if err != nil {
		return nil, err
	}

	rowsAffected, _ := result.RowsAffected()
	duration := time.Since(startTime)

	return &UpdateItemsResponse{
		Success:       true,
		RowsUpdated:   rowsAffected,
		WhereCategory: request.WhereClause.Category,
		NewPrice:      request.SetClause.Price,
		DurationMs:    duration.Milliseconds(),
		UpdatedAt:     time.Now().Format(time.RFC3339),
	}, nil
}

