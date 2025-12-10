package models

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

// DatabaseService encapsulates PostgreSQL database operations for Category B
type DatabaseService struct {
	db *sql.DB
}

// NewDatabaseService creates a new PostgreSQL database service
func NewDatabaseService(dbHost, dbPort, dbUser, dbPassword, dbName string) (*DatabaseService, error) {
	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbHost, dbPort, dbUser, dbPassword, dbName)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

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
		Database:  "PostgreSQL",
		Status:    "connected",
	}
}

// Scenario 8: Simple Read (SELECT) - GET /items/{id}
func (s *DatabaseService) GetItem(id string) (*Item, error) {
	var item Item
	query := `SELECT id, name, price, category, user_id FROM items WHERE id = $1`

	err := s.db.QueryRow(query, id).Scan(
		&item.ID, &item.Name, &item.Price, &item.Category, &item.UserID,
	)
	if err != nil {
		return nil, err
	}

	return &item, nil
}

// Scenario 9: Complex Read (JOIN) - GET /users/{id}/items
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
		WHERE u.id = $1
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

// Scenario 10: Simple Write (INSERT) - POST /items
func (s *DatabaseService) CreateItem(request CreateItemRequest) (*Item, error) {
	itemID := uuid.New().String()

	query := `INSERT INTO items (id, name, price, category, user_id) VALUES ($1, $2, $3, $4, $5) RETURNING id, name, price, category, user_id`

	var item Item
	err := s.db.QueryRow(query, itemID, request.Name, request.Price, request.Category, request.UserID).Scan(
		&item.ID, &item.Name, &item.Price, &item.Category, &item.UserID,
	)
	if err != nil {
		return nil, err
	}

	return &item, nil
}

// Scenario 11: Bulk Write (Transaction) - POST /logs/bulk
func (s *DatabaseService) BulkLogs(request BulkLogRequest) (*BulkLogResponse, error) {
	startTime := time.Now()

	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	query := `INSERT INTO logs (level, message, created_at) VALUES ($1, $2, $3)`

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
		InsertedAt:    time.Now(),
	}, nil
}

// Scenario 12: UPDATE Operation - PUT /items/update-sql-batch
func (s *DatabaseService) UpdateItemsBatch(request UpdateRequest) (*UpdateResponse, error) {
	startTime := time.Now()

	query := `UPDATE items SET price = $1 WHERE category = $2`
	result, err := s.db.Exec(query, request.SetClause.Price, request.WhereClause.Category)
	if err != nil {
		return nil, err
	}

	rowsAffected, _ := result.RowsAffected()
	duration := time.Since(startTime)

	return &UpdateResponse{
		Success:      true,
		RowsUpdated:  rowsAffected,
		WhereCategory: request.WhereClause.Category,
		NewPrice:     request.SetClause.Price,
		DurationMs:   duration.Milliseconds(),
		UpdatedAt:    time.Now(),
	}, nil
}

// Database Models based on PostgreSQL Schema

type User struct {
	ID       string `json:"id" db:"id"`
	Username string `json:"username" db:"username"`
}

type UserWithItems struct {
	User  User   `json:"user"`
	Items []Item `json:"items"`
	Count int    `json:"count"`
}

type Item struct {
	ID       string  `json:"id" db:"id"`
	Name     string  `json:"name" db:"name"`
	Price    float64 `json:"price" db:"price"`
	Category string  `json:"category" db:"category"`
	UserID   string  `json:"user_id" db:"user_id"`
}

type CreateItemRequest struct {
	Name     string  `json:"name" binding:"required"`
	Price    float64 `json:"price" binding:"required"`
	Category string  `json:"category" binding:"required"`
	UserID   string  `json:"user_id" binding:"required"`
}

type Log struct {
	ID        int64     `json:"id" db:"id"`
	Level     string    `json:"level" db:"level"`
	Message   string    `json:"message" db:"message"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type BulkLogRequest struct {
	Logs []LogEntry `json:"logs" binding:"required"`
}

type LogEntry struct {
	Level   string `json:"level" binding:"required"`
	Message string `json:"message" binding:"required"`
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

// Response Structures

type BulkLogResponse struct {
	Success       bool      `json:"success"`
	InsertedCount int       `json:"inserted_count"`
	DurationMs    int64     `json:"duration_ms"`
	InsertedAt    time.Time `json:"inserted_at"`
}

type UpdateResponse struct {
	Success      bool      `json:"success"`
	RowsUpdated  int64     `json:"rows_updated"`
	WhereCategory string    `json:"where_category"`
	NewPrice     float64   `json:"new_price"`
	DurationMs   int64     `json:"duration_ms"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Common response models
type PingResponse struct {
	Message   string    `json:"message"`
	Timestamp time.Time `json:"timestamp"`
	Database  string    `json:"database"`
	Status    string    `json:"status"`
}