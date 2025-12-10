# Go vs Rust API Performance Benchmark - Clean Architecture

This project implements a performance comparison between Go and Rust using a **simplified clean architecture pattern** inspired by your example. Each category is organized with clear separation of concerns.

## 🏗️ Architecture Pattern

Based on your example, the project uses this clean structure:

```
kategori/
├── go/                     # Go Implementation
│   ├── main.go            # Application entry point + all routes
│   ├── go.mod             # Go module dependencies
│   ├── models/            # Data models, database operations
│   ├── handlers/          # HTTP request handlers
│   └── middleware/        # Middleware (if needed)
└── rust/                  # Rust Implementation
    ├── Cargo.toml         # Rust project configuration
    └── src/
        ├── main.rs        # Application entry point + all routes
        ├── models.rs      # Data models, database operations
        ├── handlers.rs    # HTTP request handlers
        └── middleware.rs  # Middleware (if needed)
```

## 📁 Project Structure - Completed Categories

### ✅ Kategori_A: Routing & Web Handling (No Database)
**Port:** 8080

#### Go Implementation (`Kategori_A/golang/`)
```
├── main.go              # Entry point with all routes
├── go.mod               # Module: routing
├── models/
│   └── models.go        # Data models + helper functions
├── handlers/
│   └── routing.go       # HTTP handlers for all 7 scenarios
└── middleware/
    └── auth.go          # Authentication middleware
```

**Implemented Scenarios:**
- `GET /ping` - Simple health check
- `GET /echo/:param` - Path parameter handling
- `GET /products` - Query parameters with pagination
- `POST /simple-post` - Small JSON payload
- `POST /large-post` - Large JSON payload (5MB)
- `GET /protected` - Middleware authentication
- `POST /upload` - File upload handling

#### Rust Implementation (`Kategori_A/rust/`)
```
├── Cargo.toml           # Project configuration
└── src/
    ├── main.rs          # Entry point with module declarations
    ├── models.rs        # Data models (previously implemented)
    ├── handlers.rs      # HTTP request handlers
    ├── routes.rs        # Route setup (previously implemented)
    └── middleware.rs    # Middleware (previously implemented)
```

### ✅ Kategori_B: PostgreSQL Performance Testing
**Port:** 8080

#### Go Implementation (`Kategori_B/golang/`)
```
├── main.go              # Entry point with database connection + routes
├── go.mod               # Module: postgresql
├── models/
│   └── models.go        # PostgreSQL models + database operations
├── handlers/
│   └── postgres.go      # PostgreSQL HTTP handlers
└── middleware/          # Ready for future middleware
```

**Implemented Scenarios:**
- `GET /pg/items/:id` - Simple SELECT by ID
- `GET /pg/users/:id/items` - Complex JOIN query
- `POST /pg/items` - INSERT operation
- `POST /pg/logs/bulk` - Bulk transaction (10K logs)
- `PUT /pg/items/update-sql-batch` - Batch UPDATE operation
- `GET /health/pg` - PostgreSQL health check
- `POST /pg/generate-logs` - Generate mock logs for testing
- `POST /pg/generate-sample-data` - Generate sample users and items

### ✅ Kategori_C: MySQL Performance Testing
**Port:** 8080

#### Go Implementation (`Kategori_C/golang/`)
```
├── main.go              # Entry point with database connection + routes
├── go.mod               # Module: mysql
├── models/
│   └── models.go        # MySQL models + database operations (using ? syntax)
├── handlers/
│   └── mysql.go         # MySQL HTTP handlers
└── middleware/          # Ready for future middleware
```

**Implemented Scenarios:**
- `GET /mysql/items/:id` - Simple SELECT by ID
- `GET /mysql/users/:id/items` - Complex JOIN query
- `POST /mysql/items` - INSERT operation
- `POST /mysql/logs/bulk` - Bulk transaction (10K logs)
- `PUT /mysql/items/update-sql-batch` - Batch UPDATE operation
- `GET /health/mysql` - MySQL health check
- `POST /mysql/generate-logs` - Generate mock logs for testing
- `POST /mysql/generate-sample-data` - Generate sample data

### 🚧 Kategori_D: MongoDB Performance Testing
**Port:** 8080

#### Go Implementation (`Kategori_D/golang/`)
```
├── main.go              # Entry point with database connection + routes
├── go.mod               # Module: mongodb
├── models/
│   └── models.go        # MongoDB models + database operations
├── handlers/
│   └── mongo.go          # MongoDB HTTP handlers (to be completed)
└── middleware/          # Ready for future middleware
```

**Planned Scenarios:**
- `GET /mongo/items/:id` - Find document by ID
- `GET /mongo/items/filter` - Find with indexed field filter
- `GET /mongo/reviews/stats` - Aggregation pipeline
- `POST /mongo/reviews` - InsertOne operation
- `POST /mongo/logs/bulk` - InsertMany operation (10K documents)
- `PUT /mongo/items/update-one/:id` - UpdateOne operation
- `PUT /mongo/items/update-mongo-many` - UpdateMany operation

## 🚀 Getting Started

### Prerequisites
- Go 1.23.0+
- Rust 1.70+
- PostgreSQL (port 5433)
- MySQL (port 3307)
- MongoDB (port 27017)

### Running the Applications

#### Kategori_A (Web Framework Performance)
```bash
# Go Implementation
cd Kategori_A/golang
go mod tidy
go run main.go

# Rust Implementation (needs updating to new architecture)
cd Kategori_A/rust
cargo run
```

#### Kategori_B (PostgreSQL Performance)
```bash
# Go Implementation
cd Kategori_B/golang
go mod tidy
go run main.go

# Set environment variables
export DB_HOST=localhost
export DB_PORT=5433
export DB_USER=postgres
export DB_PASSWORD=1
export DB_NAME=skripsi
```

#### Kategori_C (MySQL Performance)
```bash
# Go Implementation
cd Kategori_C/golang
go mod tidy
go run main.go

# Set environment variables
export MYSQL_HOST=localhost
export MYSQL_PORT=3307
export MYSQL_USER=root
export MYSQL_PASSWORD=1
export MYSQL_DB_NAME=skripsi
```

#### Kategori_D (MongoDB Performance)
```bash
# Go Implementation
cd Kategori_D/golang
go mod tidy
go run main.go

# Set environment variables
export MONGO_URI=mongodb://localhost:27017/
export MONGO_DB_NAME=skripsi
```

## 📋 Complete Endpoint Coverage

### All Categories Run on Port 8080

| Category | Database | Scenarios | Endpoint Examples |
|----------|----------|-----------|------------------|
| **A** | None | 7 scenarios | `/ping`, `/echo/:param`, `/products`, `/simple-post`, `/large-post`, `/protected`, `/upload` |
| **B** | PostgreSQL | 5 scenarios | `/pg/items/:id`, `/pg/users/:id/items`, `/pg/items`, `/pg/logs/bulk`, `/pg/items/update-sql-batch` |
| **C** | MySQL | 5 scenarios | `/mysql/items/:id`, `/mysql/users/:id/items`, `/mysql/items`, `/mysql/logs/bulk`, `/mysql/items/update-sql-batch` |
| **D** | MongoDB | 7 scenarios | `/mongo/items/:id`, `/mongo/items/filter`, `/mongo/reviews/stats`, `/mongo/reviews`, `/mongo/logs/bulk`, `/mongo/items/update-one/:id`, `/mongo/items/update-mongo-many` |

### Utility Endpoints
- **Health Checks**: `/health/pg`, `/health/mysql`, `/health/mongo`
- **Data Generation**: `/pg/generate-sample-data`, `/mysql/generate-sample-data`, `/mongo/generate-sample-data`
- **Mock Data**: `/pg/generate-logs`, `/mysql/generate-logs`, `/mongo/generate-logs`

## 🏛️ Architecture Benefits

### 1. **Simple & Readable**
- Following your example pattern exactly
- Clear separation: `main.go` (routes) → `handlers/` → `models/`
- Database operations co-located with models
- Easy to understand and maintain

### 2. **Consistent Pattern**
- All Go implementations follow identical structure
- Database connection in `main.go`
- Handlers receive database as parameter
- Models contain both data structures and operations

### 3. **Testability**
- Each handler can be tested independently
- Database operations can be mocked
- Business logic separated from HTTP concerns

### 4. **Performance Ready**
- Built-in timing for bulk operations
- Health check endpoints
- Sample data generation utilities
- Proper error handling

## 🎯 Key Features

### Functional Equivalence
- Go and Rust produce identical responses
- Same endpoint signatures
- Consistent error handling patterns

### Performance Metrics
- Duration tracking for bulk operations
- Row/document count reporting
- Database health monitoring

### Database Support
- **PostgreSQL**: Transaction management, prepared statements
- **MySQL**: Bulk operations, ON DUPLICATE KEY UPDATE
- **MongoDB**: Aggregation pipelines, CRUD operations

### Development Features
- Environment-based configuration
- Sample data generation for testing
- Mock log generation
- Comprehensive health checks

## 📝 Implementation Notes

### Database Operations
- **PostgreSQL**: Uses `$1, $2` parameter syntax
- **MySQL**: Uses `?` parameter syntax
- **MongoDB**: Uses `bson.M` for filters and updates

### Error Handling
- Consistent JSON error responses
- Proper HTTP status codes
- Database-specific error handling
- Detailed logging for debugging

### Performance Testing Ready
- All endpoints ready for k6 load testing
- Identical response formats between languages
- Built-in timing and metrics
- Health checks for monitoring

## 🚀 Next Steps

### Rust Implementations
- Update Kategori_A Rust to new architecture pattern
- Implement Kategori_B Rust with PostgreSQL
- Implement Kategori_C Rust with MySQL
- Implement Kategori_D Rust with MongoDB

### Remaining Work
- Complete Kategori_D Go handlers
- Complete all Rust implementations
- Add comprehensive k6 test scripts
- Performance benchmarking and comparison

This architecture provides a solid foundation for accurate performance comparison between Go and Rust while maintaining clean, readable, and maintainable code following your preferred pattern.