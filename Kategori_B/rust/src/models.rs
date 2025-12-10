use serde::{Deserialize, Serialize};
use chrono::{DateTime, Utc};
use deadpool_postgres::{Config, Pool, Runtime};
use std::env;
use tokio_postgres::NoTls;

#[derive(Clone)]
pub struct DatabaseService {
    pool: Pool,
}

impl DatabaseService {
    pub async fn new(db_host: &str, db_port: &str, db_user: &str, db_password: &str, db_name: &str) -> Result<Self, Box<dyn std::error::Error>> {
        let mut cfg = Config::new();

        cfg.host = Some(db_host.to_string());
        cfg.port = Some(db_port.parse()?);
        cfg.user = Some(db_user.to_string());
        cfg.password = Some(db_password.to_string());
        cfg.dbname = Some(db_name.to_string());

        let pool = cfg.create_pool(Some(Runtime::Tokio1), NoTls)?;

        let _ = pool.get().await?;

        println!("Successfully connected to PostgreSQL database");
        Ok(DatabaseService { pool })
    }

    pub async fn from_env() -> Result<Self, Box<dyn std::error::Error>> {
        let db_host = env::var("DB_HOST").unwrap_or_else(|_| "localhost".to_string());
        let db_port = env::var("DB_PORT").unwrap_or_else(|_| "5433".to_string());
        let db_user = env::var("DB_USER").unwrap_or_else(|_| "postgres".to_string());
        let db_password = env::var("DB_PASSWORD").unwrap_or_else(|_| "1".to_string());
        let db_name = env::var("DB_NAME").unwrap_or_else(|_| "skripsi".to_string());

        Self::new(&db_host, &db_port, &db_user, &db_password, &db_name).await
    }

    pub fn ping(&self) -> PingResponse {
        PingResponse {
            message: "pong".to_string(),
            timestamp: Utc::now(),
            database: "PostgreSQL".to_string(),
            status: "connected".to_string(),
        }
    }

    // Scenario 8: Simple Read (SELECT) - GET /items/{id}
    pub async fn get_item(&self, id: &str) -> Result<Item, Box<dyn std::error::Error>> {
        let client = self.pool.get().await?;
        let query = "SELECT id, name, price::float8, category, user_id FROM items WHERE id = $1";

        let row = client.query_one(query, &[&id]).await?;

        Ok(Item {
            id: row.get(0),
            name: row.get(1),
            price: row.get(2),
            category: row.get(3),
            user_id: row.get(4),
        })
    }

    // Scenario 9: Complex Read (JOIN) - GET /users/{id}/items
    pub async fn get_user_with_items(&self, user_id: &str) -> Result<UserWithItems, Box<dyn std::error::Error>> {
        let client = self.pool.get().await?;
        let query = r#"
            SELECT
                u.id as user_id,
                u.username,
                i.id as item_id,
                i.name as item_name,
                i.price::float8 as item_price,
                i.category as item_category,
                i.user_id as item_user_id
            FROM users u
            LEFT JOIN items i ON u.id = i.user_id
            WHERE u.id = $1
            ORDER BY i.id
        "#;

        let rows = client.query(query, &[&user_id]).await?;

        let mut user: Option<User> = None;
        let mut items: Vec<Item> = Vec::new();

        for row in &rows {
            // Get user info from first row
            if user.is_none() {
                user = Some(User {
                    id: row.get(0),
                    username: row.get(1),
                });
            }

            // Add item if it exists (LEFT JOIN may produce NULL for items)
            let item_id: Option<String> = row.get(2);
            if item_id.is_some() {
                items.push(Item {
                    id: item_id.unwrap(),
                    name: row.get::<_, Option<String>>(3).unwrap_or_default(),
                    price: row.get::<_, Option<f64>>(4).unwrap_or(0.0),
                    category: row.get::<_, Option<String>>(5).unwrap_or_default(),
                    user_id: row.get::<_, Option<String>>(6).unwrap_or_default(),
                });
            }
        }

        // Check if user was found
        let user = user.ok_or("user not found")?;

        let count = items.len();
        
        Ok(UserWithItems {
            user,
            items,
            count,
        })
    }

    // Scenario 10: Simple Write (INSERT) - POST /items
    pub async fn create_item(&self, request: CreateItemRequest) -> Result<Item, Box<dyn std::error::Error>> {
        let client = self.pool.get().await?;
        let item_id = uuid::Uuid::new_v4().to_string();

        let query = "INSERT INTO items (id, name, price, category, user_id) VALUES ($1, $2, $3::numeric, $4, $5) RETURNING id, name, price::float8, category, user_id";

        let row = client.query_one(
            query,
            &[&item_id, &request.name, &request.price, &request.category, &request.user_id]
        ).await?;

        Ok(Item {
            id: row.get(0),
            name: row.get(1),
            price: row.get(2),
            category: row.get(3),
            user_id: row.get(4),
        })
    }

    // Scenario 11: Bulk Write (Transaction) - POST /logs/bulk
    pub async fn bulk_logs(&self, request: BulkLogRequest) -> Result<BulkLogResponse, Box<dyn std::error::Error>> {
        let mut client = self.pool.get().await?;
        let start_time = std::time::Instant::now();

        let transaction = client.transaction().await?;

        let query = "INSERT INTO logs (level, message, created_at) VALUES ($1, $2, $3)";

        for log_entry in &request.logs {
            transaction.execute(query, &[&log_entry.level, &log_entry.message, &Utc::now()]).await?;
        }

        transaction.commit().await?;

        let duration = start_time.elapsed();

        Ok(BulkLogResponse {
            success: true,
            inserted_count: request.logs.len(),
            duration_ms: duration.as_millis() as i64,
            inserted_at: Utc::now(),
        })
    }

    // Scenario 12: UPDATE Operation - PUT /items/update-sql-batch
    pub async fn update_items_batch(&self, request: UpdateRequest) -> Result<UpdateResponse, Box<dyn std::error::Error>> {
        let client = self.pool.get().await?;
        let start_time = std::time::Instant::now();

        let query = "UPDATE items SET price = $1::numeric WHERE category = $2";
        let rows_affected = client.execute(query, &[&request.set_clause.price, &request.where_clause.category]).await?;

        let duration = start_time.elapsed();

        Ok(UpdateResponse {
            success: true,
            rows_updated: rows_affected,
            where_category: request.where_clause.category,
            new_price: request.set_clause.price,
            duration_ms: duration.as_millis() as i64,
            updated_at: Utc::now(),
        })
    }
}

// Database Models based on PRD.md PostgreSQL Schema

#[derive(Debug, Serialize, Deserialize)]
pub struct User {
    pub id: String,
    pub username: String,
}

#[derive(Debug, Serialize)]
pub struct UserWithItems {
    pub user: User,
    pub items: Vec<Item>,
    pub count: usize,
}

#[derive(Debug, Serialize)]
pub struct Item {
    pub id: String,
    pub name: String,
    pub price: f64,
    pub category: String,
    pub user_id: String,
}

#[derive(Debug, Serialize, Deserialize)]
pub struct CreateItemRequest {
    pub name: String,
    pub price: f64,
    pub category: String,
    pub user_id: String,
}

#[derive(Debug, Serialize)]
pub struct Log {
    pub id: i64,
    pub level: String,
    pub message: String,
    pub created_at: DateTime<Utc>,
}

#[derive(Debug, Serialize, Deserialize)]
pub struct BulkLogRequest {
    pub logs: Vec<LogEntry>,
}

#[derive(Debug, Serialize, Deserialize)]
pub struct LogEntry {
    pub level: String,
    pub message: String,
}

#[derive(Debug, Deserialize)]
pub struct UpdateRequest {
    pub where_clause: WhereClause,
    pub set_clause: SetClause,
}

#[derive(Debug, Deserialize)]
pub struct WhereClause {
    pub category: String,
}

#[derive(Debug, Deserialize)]
pub struct SetClause {
    pub price: f64,
}

// Response Structures

#[derive(Debug, Serialize)]
pub struct BulkLogResponse {
    pub success: bool,
    pub inserted_count: usize,
    pub duration_ms: i64,
    pub inserted_at: DateTime<Utc>,
}

#[derive(Debug, Serialize)]
pub struct UpdateResponse {
    pub success: bool,
    pub rows_updated: u64,
    pub where_category: String,
    pub new_price: f64,
    pub duration_ms: i64,
    pub updated_at: DateTime<Utc>,
}

// Common response models
#[derive(Debug, Serialize)]
pub struct PingResponse {
    pub message: String,
    pub timestamp: DateTime<Utc>,
    pub database: String,
    pub status: String,
}