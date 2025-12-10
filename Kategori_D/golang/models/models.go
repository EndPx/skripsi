package models

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type Item struct {
	ID       string  `json:"id" bson:"_id"`
	Name     string  `json:"name" bson:"name"`
	Price    float64 `json:"price" bson:"price"`
	Category string  `json:"category" bson:"category"`
	UserID   string  `json:"user_id" bson:"user_id"`
}

type User struct {
	ID       string `json:"id" bson:"_id"`
	Username string `json:"username" bson:"username"`
}

type Review struct {
	ID        primitive.ObjectID `json:"_id" bson:"_id"`
	ProductID string             `json:"product_id" bson:"product_id"`
	Rating    int                 `json:"rating" bson:"rating"`
	Comment   string              `json:"comment" bson:"comment"`
}

type Log struct {
	ID        primitive.ObjectID `json:"_id" bson:"_id"`
	Level     string              `json:"level" bson:"level"`
	Message   string              `json:"message" bson:"message"`
	CreatedAt time.Time           `json:"created_at" bson:"created_at"`
}

type CreateItemRequest struct {
	Name     string  `json:"name" binding:"required"`
	Price    float64 `json:"price" binding:"required"`
	Category string  `json:"category"`
	UserID   string  `json:"user_id" binding:"required"`
}

type CreateReviewRequest struct {
	ProductID string `json:"product_id" binding:"required"`
	Rating    int    `json:"rating" binding:"required,min=1,max=5"`
	Comment   string `json:"comment"`
}

type BulkLogRequest struct {
	Logs []LogEntry `json:"logs"`
}

type LogEntry struct {
	Level   string `json:"level"`
	Message string `json:"message"`
}

type ItemFilterRequest struct {
	Category string  `json:"category"`
	MinPrice float64 `json:"min_price"`
}

type UpdateRequest struct {
	Where WhereClause `json:"where"`
	Set   SetClause   `json:"set"`
}

type WhereClause struct {
	Category string `json:"category"`
}

type SetClause struct {
	Price float64 `json:"price"`
}

type ItemResponse struct {
	Item  Item `json:"item"`
	Found bool `json:"found"`
}

type ItemsResponse struct {
	Items   []Item  `json:"items"`
	Count   int     `json:"count"`
	Filters Filters `json:"filters"`
}

type Filters struct {
	Category  string  `json:"category"`
	MinPrice  float64 `json:"min_price"`
}

type CreateItemResponse struct {
	Success   bool   `json:"success"`
	ItemID    string `json:"item_id"`
	Name      string `json:"name"`
	Price     float64 `json:"price"`
	CreatedAt string `json:"created_at"`
}

type CreateReviewResponse struct {
	Success    bool   `json:"success"`
	ReviewID   string `json:"review_id"`
	ProductID  string `json:"product_id"`
	Rating     int    `json:"rating"`
	CreatedAt  string `json:"created_at"`
}

type BulkLogResponse struct {
	Success       bool   `json:"success"`
	InsertedCount int    `json:"inserted_count"`
	DurationMs    int64  `json:"duration_ms"`
	InsertedAt    string `json:"inserted_at"`
}

type UpdateOneResponse struct {
	Success       bool     `json:"success"`
	MatchedCount  int64    `json:"matched_count"`
	ModifiedCount int64    `json:"modified_count"`
	NewPrice      float64  `json:"new_price"`
	DurationMs    int64    `json:"duration_ms"`
	UpdatedAt     string   `json:"updated_at"`
}

type UpdateManyResponse struct {
	Success       bool     `json:"success"`
	MatchedCount  int64    `json:"matched_count"`
	ModifiedCount int64    `json:"modified_count"`
	WhereCategory string   `json:"where_category"`
	NewPrice      float64  `json:"new_price"`
	DurationMs    int64    `json:"duration_ms"`
	UpdatedAt     string   `json:"updated_at"`
}

type ReviewsStatsResponse struct {
	Stats      []bson.M `json:"stats"`
	Count      int      `json:"count"`
	GeneratedAt string   `json:"generated_at"`
}

type HealthResponse struct {
	Status   string `json:"status"`
	Database string `json:"database"`
	Type     string `json:"type"`
	Timestamp string `json:"timestamp"`
}

// MongoDB operations
func SelectItemByID(collection *mongo.Collection, id string) (*Item, error) {
	var item Item
	err := collection.FindOne(context.Background(), bson.M{"_id": id}).Decode(&item)
	return &item, err
}

func SelectItemsWithFilter(collection *mongo.Collection, category string, minPrice float64) (*ItemsResponse, error) {
	filter := bson.M{}
	if category != "" {
		filter["category"] = category
	}
	if minPrice > 0 {
		filter["price"] = bson.M{"$gte": minPrice}
	}

	cursor, err := collection.Find(context.Background(), filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	var items []Item
	if err := cursor.All(context.Background(), &items); err != nil {
		return nil, err
	}

	return &ItemsResponse{
		Items: items,
		Count: len(items),
		Filters: Filters{
			Category: category,
			MinPrice: minPrice,
		},
	}, nil
}

func InsertItem(collection *mongo.Collection, req *CreateItemRequest) (*CreateItemResponse, error) {
	itemID := GenerateItemID()

	item := Item{
		ID:       itemID,
		Name:     req.Name,
		Price:    req.Price,
		Category: req.Category,
		UserID:   req.UserID,
	}

	_, err := collection.InsertOne(context.Background(), item)
	if err != nil {
		return nil, err
	}

	return &CreateItemResponse{
		Success:   true,
		ItemID:    itemID,
		Name:      req.Name,
		Price:     req.Price,
		CreatedAt: time.Now().Format(time.RFC3339),
	}, nil
}

func InsertReview(collection *mongo.Collection, req *CreateReviewRequest) (*CreateReviewResponse, error) {
	review := Review{
		ProductID: req.ProductID,
		Rating:    req.Rating,
		Comment:   req.Comment,
	}

	result, err := collection.InsertOne(context.Background(), review)
	if err != nil {
		return nil, err
	}

	return &CreateReviewResponse{
		Success:   true,
		ReviewID:  result.InsertedID.(primitive.ObjectID).Hex(),
		ProductID: req.ProductID,
		Rating:    req.Rating,
		CreatedAt: time.Now().Format(time.RFC3339),
	}, nil
}

func InsertBulkLogs(collection *mongo.Collection, req *BulkLogRequest) (*BulkLogResponse, error) {
	var documents []interface{}
	for _, logEntry := range req.Logs {
		document := Log{
			Level:     logEntry.Level,
			Message:   logEntry.Message,
			CreatedAt: time.Now(),
		}
		documents = append(documents, document)
	}

	startTime := time.Now()
	result, err := collection.InsertMany(context.Background(), documents)
	if err != nil {
		return nil, err
	}
	duration := time.Since(startTime)

	return &BulkLogResponse{
		Success:       true,
		InsertedCount: len(result.InsertedIDs),
		DurationMs:    duration.Milliseconds(),
		InsertedAt:    time.Now().Format(time.RFC3339),
	}, nil
}

func UpdateOneItem(collection *mongo.Collection, id string, price float64) (*UpdateOneResponse, error) {
	startTime := time.Now()

	filter := bson.M{"_id": id}
	update := bson.M{"$set": bson.M{"price": price}}

	result, err := collection.UpdateOne(context.Background(), filter, update)
	if err != nil {
		return nil, err
	}
	duration := time.Since(startTime)

	return &UpdateOneResponse{
		Success:       true,
		MatchedCount:  result.MatchedCount,
		ModifiedCount: result.ModifiedCount,
		NewPrice:      price,
		DurationMs:    duration.Milliseconds(),
		UpdatedAt:     time.Now().Format(time.RFC3339),
	}, nil
}

func UpdateManyItems(collection *mongo.Collection, category string, price float64) (*UpdateManyResponse, error) {
	startTime := time.Now()

	filter := bson.M{"category": category}
	update := bson.M{"$set": bson.M{"price": price}}

	result, err := collection.UpdateMany(context.Background(), filter, update)
	if err != nil {
		return nil, err
	}
	duration := time.Since(startTime)

	return &UpdateManyResponse{
		Success:       true,
		MatchedCount:  result.MatchedCount,
		ModifiedCount: result.ModifiedCount,
		WhereCategory: category,
		NewPrice:      price,
		DurationMs:    duration.Milliseconds(),
		UpdatedAt:     time.Now().Format(time.RFC3339),
	}, nil
}

func GetReviewsStats(collection *mongo.Collection) (*ReviewsStatsResponse, error) {
	pipeline := []bson.M{
		{"$group": bson.M{
			"_id":         "$product_id",
			"avg_rating":  bson.M{"$avg": "$rating"},
			"total_reviews": bson.M{"$sum": 1},
		}},
		{"$sort": bson.M{"avg_rating": -1}},
		{"$limit": 10},
	}

	cursor, err := collection.Aggregate(context.Background(), pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	var results []bson.M
	if err := cursor.All(context.Background(), &results); err != nil {
		return nil, err
	}

	return &ReviewsStatsResponse{
		Stats:      results,
		Count:      len(results),
		GeneratedAt: time.Now().Format(time.RFC3339),
	}, nil
}

func CheckDatabaseHealth(client *mongo.Client) (*HealthResponse, error) {
	ctx := context.Background()
	err := client.Ping(ctx)
	if err != nil {
		return &HealthResponse{
			Status:   "unhealthy",
			Database: "disconnected",
			Type:     "mongodb",
			Timestamp: time.Now().Format(time.RFC3339),
		}, err
	}

	return &HealthResponse{
		Status:   "healthy",
		Database: "connected",
		Type:     "mongodb",
		Timestamp: time.Now().Format(time.RFC3339),
	}, nil
}

// Helper functions
func GenerateItemID() string {
	return "item_" + time.Now().Format("20060102150405")
}

func GenerateMockLogs(count int) *BulkLogRequest {
	logs := make([]LogEntry, count)
	levels := []string{"info", "warning", "error", "debug"}

	for i := 0; i < count; i++ {
		logs[i] = LogEntry{
			Level:   levels[i%len(levels)],
			Message: "Mock log entry " + string(rune(i+1)),
		}
	}

	return &BulkLogRequest{Logs: logs}
}

func GenerateSampleUsers(db *mongo.Database, count int) error {
	collection := db.Collection("users")
	var documents []interface{}

	for i := 0; i < count; i++ {
		userID := "user_" + string(rune(i+1))
		username := "user" + string(rune(i+1))

		document := User{
			ID:       userID,
			Username: username,
		}
		documents = append(documents, document)
	}

	_, err := collection.InsertMany(context.Background(), documents)
	return err
}

func GenerateSampleItems(db *mongo.Database, count int) error {
	if err := GenerateSampleUsers(db, 10); err != nil {
		return err
	}

	collection := db.Collection("items")
	categories := []string{"electronics", "books", "clothing", "food", "sports"}
	var documents []interface{}

	for i := 0; i < count; i++ {
		itemID := "item_" + string(rune(i+1))
		name := "Sample Item " + string(rune(i+1))
		price := 10.0 + float64(i%100)*1.5
		category := categories[i%len(categories)]
		userID := "user_" + string(rune((i%10)+1))

		document := Item{
			ID:       itemID,
			Name:     name,
			Price:    price,
			Category: category,
			UserID:   userID,
		}
		documents = append(documents, document)
	}

	_, err := collection.InsertMany(context.Background(), documents)
	return err
}

func GenerateSampleReviews(db *mongo.Database, count int) error {
	collection := db.Collection("reviews")
	var documents []interface{}

	for i := 0; i < count; i++ {
		productID := "item_" + string(rune((i%1000)+1))
		rating := (i % 5) + 1
		comment := "Sample review " + string(rune(i+1))

		document := Review{
			ProductID: productID,
			Rating:    rating,
			Comment:   comment,
		}
		documents = append(documents, document)
	}

	_, err := collection.InsertMany(context.Background(), documents)
	return err
}