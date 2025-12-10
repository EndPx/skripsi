use serde::{Deserialize, Serialize};
use chrono::{DateTime, Utc};
use mysql_async::{Pool, PooledConn, OptsBuilder};
use std::env;
use uuid::Uuid;

// MySQL Database Service with Connection Pool
#[derive(Clone)]
pub struct DatabaseService {
    pub pool: Pool,
}

impl DatabaseService {
    pub async fn new() -> Result<Self, Box<dyn std::error::Error>> {
        let database_url = format!(
            "mysql://{}:{}@{}:{}/{}",
            env::var("MYSQL_USER").unwrap_or_else(|_| "root".to_string()),
            env::var("MYSQL_PASSWORD").unwrap_or_else(|_| "1".to_string()),
            env::var("MYSQL_HOST").unwrap_or_else(|_| "localhost".to_string()),
            env::var("MYSQL_PORT").unwrap_or_else(|_| "3307".to_string()),
            env::var("MYSQL_DB_NAME").unwrap_or_else(|_| "skripsi".to_string())
        );

        let pool = Pool::new(OptsBuilder::from_opts(&database_url)?);

        // Test connection
        let mut conn = pool.get_conn().await?;
        let _: Option<String> = conn.query_first("SELECT 1").await?;

        println!("Successfully created MySQL connection pool");
        Ok(DatabaseService { pool })
    }

    // Get a connection from the pool
    async fn get_connection(&self) -> Result<PooledConn, Box<dyn std::error::Error>> {
        Ok(self.pool.get_conn().await?)
    }

    // Scenario 13: Simple Read (SELECT)
    pub async fn get_item(&self, id: &str) -> Result<Item, Box<dyn std::error::Error>> {
        let mut conn = self.get_connection().await?;

        let item: Option<Item> = conn
            .exec_first(
                "SELECT id, name, price, category, user_id FROM items WHERE id = ?",
                (id,)
            )
            .await?;

        match item {
            Some(item) => Ok(item),
            None => Err("Item not found".into()),
        }
    }

    // Scenario 14: Complex Read (JOIN)
    pub async fn get_user_with_items(&self, user_id: &str) -> Result<UserWithItems, Box<dyn std::error::Error>> {
        let mut conn = self.get_connection().await?;

        let query = r#"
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
        "#;

        let results: Vec<(String, String, Option<String>, Option<String>, Option<f64>, Option<String>, Option<String>)> =
            conn.exec(query, (user_id,)).await?;

        if results.is_empty() {
            return Err("User not found".into());
        }

        let mut user: Option<User> = None;
        let mut items: Vec<Item> = Vec::new();

        for (uid, username, item_id, item_name, item_price, item_category, item_user_id) in results {
            // Get user info from first row
            if user.is_none() {
                user = Some(User {
                    id: uid,
                    username,
                });
            }

            // Add item if it exists (LEFT JOIN may produce NULL for items)
            if let (Some(item_id), Some(item_name), Some(item_price), Some(item_category), Some(item_user_id)) =
                (item_id, item_name, item_price, item_category, item_user_id) {
                items.push(Item {
                    id: item_id,
                    name: item_name,
                    price: item_price,
                    category: item_category,
                    user_id: item_user_id,
                });
            }
        }

        let user = user.ok_or("User not found")?;

        Ok(UserWithItems {
            user,
            count: items.len(),
            items,
        })
    }

    // Scenario 15: Simple Write (INSERT)
    pub async fn create_item(&self, request: CreateItemRequest) -> Result<Item, Box<dyn std::error::Error>> {
        let mut conn = self.get_connection().await?;
        let item_id = Uuid::new_v4().to_string();

        conn.exec_drop(
            "INSERT INTO items (id, name, price, category, user_id) VALUES (?, ?, ?, ?, ?)",
            (&item_id, &request.name, request.price, &request.category, &request.user_id)
        ).await?;

        Ok(Item {
            id: item_id,
            name: request.name,
            price: request.price,
            category: request.category,
            user_id: request.user_id,
        })
    }

    // Scenario 16: Bulk Write (Transaction)
    pub async fn bulk_logs(&self, request: BulkLogRequest) -> Result<BulkLogResponse, Box<dyn std::error::Error>> {
        let mut conn = self.get_connection().await?;
        let start_time = std::time::Instant::now();
        let logs_count = request.logs.len();

        let mut transaction = conn.start_transaction(TxOpts::default()).await?;

        for log_entry in &request.logs {
            transaction.exec_drop(
                "INSERT INTO logs (level, message, created_at) VALUES (?, ?, ?)",
                (&log_entry.level, &log_entry.message, chrono::Utc::now())
            ).await?;
        }

        transaction.commit().await?;

        let duration = start_time.elapsed();

        Ok(BulkLogResponse {
            success: true,
            inserted_count: logs_count,
            duration_ms: duration.as_millis(),
            inserted_at: chrono::Utc::now(),
        })
    }

    // Scenario 17: UPDATE Operation
    pub async fn update_items_batch(&self, request: UpdateRequest) -> Result<UpdateResponse, Box<dyn std::error::Error>> {
        let mut conn = self.get_connection().await?;
        let start_time = std::time::Instant::now();

        let rows_affected = conn.exec_iter(
            "UPDATE items SET price = ? WHERE category = ?",
            (&request.set_clause.price, &request.where_clause.category)
        ).await?.affected_rows();

        let duration = start_time.elapsed();

        Ok(UpdateResponse {
            success: true,
            rows_updated: rows_affected,
            where_category: request.where_clause.category,
            new_price: request.set_clause.price,
            duration_ms: duration.as_millis(),
            updated_at: chrono::Utc::now(),
        })
    }
}

// Database Models
#[derive(Debug, Serialize, Deserialize, mysql_async::FromRow)]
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

#[derive(Debug, Serialize, Deserialize, mysql_async::FromRow)]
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

#[derive(Debug, Serialize, Deserialize)]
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
    pub duration_ms: u128,
    pub inserted_at: DateTime<Utc>,
}

#[derive(Debug, Serialize)]
pub struct UpdateResponse {
    pub success: bool,
    pub rows_updated: u64,
    pub where_category: String,
    pub new_price: f64,
    pub duration_ms: u128,
    pub updated_at: DateTime<Utc>,
}

#[derive(Debug, Serialize)]
pub struct PingResponse {
    pub message: String,
    pub timestamp: DateTime<Utc>,
    pub database: String,
    pub status: String,
}

use mysql_async::prelude::TxOpts;