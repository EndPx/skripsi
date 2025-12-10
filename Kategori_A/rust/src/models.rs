use serde::{Deserialize, Serialize};
use chrono::{DateTime, Utc};
use std::collections::HashMap;

// Data Models and Response Structures
#[derive(Debug, Serialize, Deserialize)]
pub struct Product {
    pub id: i32,
    pub name: String,
    pub price: f64,
    pub category: String,
    pub in_stock: bool,
    pub description: String,
}

#[derive(Debug, Serialize)]
pub struct PingResponse {
    pub message: String,
    pub timestamp: DateTime<Utc>,
    pub status: String,
}

#[derive(Debug, Serialize)]
pub struct EchoResponse {
    pub echo: String,
    pub received: bool,
    pub length: usize,
}

#[derive(Debug, Serialize)]
pub struct ProductsResponse {
    pub products: Vec<Product>,
    pub pagination: Pagination,
    pub filters: Filters,
}

#[derive(Debug, Serialize)]
pub struct Pagination {
    pub page: i32,
    pub limit: i32,
    pub total: i32,
}

#[derive(Debug, Serialize)]
pub struct Filters {
    pub category: Option<String>,
    pub min_price: Option<f64>,
    pub max_price: Option<f64>,
    pub sort_by: String,
}

#[derive(Debug, Serialize)]
pub struct PostJSONResponse {
    pub success: bool,
    pub received: serde_json::Value,
}

#[derive(Debug, Serialize)]
pub struct ProtectedResponse {
    pub message: String,
    pub user: serde_json::Value,
    pub timestamp: DateTime<Utc>,
}

#[derive(Debug, Serialize)]
pub struct UploadResponse {
    pub success: bool,
    pub filename: String,
    pub size: u64,
    pub content_type: Option<String>,
    pub saved_at: String,
    pub timestamp: DateTime<Utc>,
}

// Business Logic Service
#[derive(Clone)]
pub struct RoutingService;

impl RoutingService {
    pub fn new() -> Self {
        Self
    }

    pub fn generate_ping_response(&self) -> PingResponse {
        PingResponse {
            message: "pong".to_string(),
            timestamp: chrono::Utc::now(),
            status: "ok".to_string(),
        }
    }

    pub fn generate_echo_response(&self, param: String) -> EchoResponse {
        EchoResponse {
            echo: param.clone(),
            received: true,
            length: param.len(),
        }
    }

    pub fn parse_query_params(&self, params: &HashMap<String, String>) -> (Option<String>, Option<f64>, Option<f64>, String, i32, i32) {
        let category = params.get("category").cloned();
        let min_price = params.get("min_price").and_then(|s| s.parse().ok());
        let max_price = params.get("max_price").and_then(|s| s.parse().ok());
        let sort_by = params.get("sort_by").cloned().unwrap_or_else(|| "name".to_string());
        let page = params.get("page").and_then(|s| s.parse().ok()).unwrap_or(1);
        let limit = params.get("limit").and_then(|s| s.parse().ok()).unwrap_or(10);

        (category, min_price, max_price, sort_by, page, limit)
    }

    pub fn generate_products(
        &self,
        category: Option<String>,
        min_price: Option<f64>,
        max_price: Option<f64>,
        sort_by: String,
        page: i32,
        limit: i32,
    ) -> ProductsResponse {
        let products: Vec<Product> = (0..limit).map(|i| Product {
            id: i + 1,
            name: format!("Product {}", i + 1),
            price: 10.0 + i as f64 * 5.5,
            category: category.clone().unwrap_or_default(),
            in_stock: i % 2 == 0,
            description: format!("Description for product {}", i + 1),
        }).collect();

        ProductsResponse {
            products,
            pagination: Pagination { page, limit, total: 100 },
            filters: Filters {
                category,
                min_price,
                max_price,
                sort_by,
            },
        }
    }

    pub fn process_post_json(&self, json_data: serde_json::Value) -> PostJSONResponse {
        PostJSONResponse {
            success: true,
            received: json_data,
        }
    }

    pub fn generate_protected_response(&self) -> ProtectedResponse {
        let user = serde_json::json!({
            "id": 1,
            "name": "Test User",
            "role": "admin"
        });

        ProtectedResponse {
            message: "You have access to protected resource".to_string(),
            user,
            timestamp: chrono::Utc::now(),
        }
    }

    pub fn generate_upload_response(&self, filename: String, size: u64, content_type: Option<String>) -> UploadResponse {
        let saved_at = format!("uploads/{}", filename);
        UploadResponse {
            success: true,
            filename,
            size,
            content_type,
            saved_at,
            timestamp: chrono::Utc::now(),
        }
    }
}