use warp::{Filter, Reply};
use serde_json::json;
use crate::models::{DatabaseService, PingResponse};

// CORS configuration
pub fn cors() -> warp::cors::Builder {
    warp::cors()
        .allow_any_origin()
        .allow_headers(vec!["content-type"])
        .allow_methods(vec!["GET", "POST", "PUT"])
}

// Database service filter
pub fn with_db(db: DatabaseService) -> impl Filter<Extract = (DatabaseService,), Error = std::convert::Infallible> + Clone {
    warp::any().map(move || db.clone())
}

// Handlers

// Health check / ping handler
pub async fn ping_handler(db: DatabaseService) -> Result<impl Reply, warp::Rejection> {
    let response = PingResponse {
        message: "pong".to_string(),
        timestamp: chrono::Utc::now(),
        database: "MySQL".to_string(),
        status: "connected".to_string(),
    };

    Ok(warp::reply::json(&response))
}

// Scenario 13: Simple Read (SELECT) - GET /items/{id}
pub async fn get_item_handler(
    id: String,
    db: DatabaseService,
) -> Result<impl Reply, warp::Rejection> {
    match db.get_item(&id).await {
        Ok(item) => Ok(warp::reply::json(&item)),
        Err(_) => {
            let error_response = json!({
                "error": "Item not found",
                "id": id
            });
            Ok(warp::reply::with_status(
                warp::reply::json(&error_response),
                warp::http::StatusCode::NOT_FOUND,
            ))
        }
    }
}

// Scenario 14: Complex Read (JOIN) - GET /users/{id}/items
pub async fn get_user_items_handler(
    user_id: String,
    db: DatabaseService,
) -> Result<impl Reply, warp::Rejection> {
    match db.get_user_with_items(&user_id).await {
        Ok(user_with_items) => Ok(warp::reply::json(&user_with_items)),
        Err(_) => {
            let error_response = json!({
                "error": "User not found",
                "id": user_id
            });
            Ok(warp::reply::with_status(
                warp::reply::json(&error_response),
                warp::http::StatusCode::NOT_FOUND,
            ))
        }
    }
}

// Scenario 15: Simple Write (INSERT) - POST /items
pub async fn create_item_handler(
    request: crate::models::CreateItemRequest,
    db: DatabaseService,
) -> Result<impl Reply, warp::Rejection> {
    match db.create_item(request).await {
        Ok(item) => Ok(warp::reply::with_status(
            warp::reply::json(&item),
            warp::http::StatusCode::CREATED,
        )),
        Err(_) => {
            let error_response = json!({
                "error": "Failed to create item"
            });
            Ok(warp::reply::with_status(
                warp::reply::json(&error_response),
                warp::http::StatusCode::INTERNAL_SERVER_ERROR,
            ))
        }
    }
}

// Scenario 16: Bulk Write (Transaction) - POST /logs/bulk
pub async fn bulk_logs_handler(
    request: crate::models::BulkLogRequest,
    db: DatabaseService,
) -> Result<impl Reply, warp::Rejection> {
    match db.bulk_logs(request).await {
        Ok(response) => Ok(warp::reply::json(&response)),
        Err(_) => {
            let error_response = json!({
                "error": "Failed to insert logs"
            });
            Ok(warp::reply::with_status(
                warp::reply::json(&error_response),
                warp::http::StatusCode::INTERNAL_SERVER_ERROR,
            ))
        }
    }
}

// Scenario 17: UPDATE Operation - PUT /items/update-sql-batch
pub async fn update_items_batch_handler(
    request: crate::models::UpdateRequest,
    db: DatabaseService,
) -> Result<impl Reply, warp::Rejection> {
    match db.update_items_batch(request).await {
        Ok(response) => Ok(warp::reply::json(&response)),
        Err(_) => {
            let error_response = json!({
                "error": "Failed to update items"
            });
            Ok(warp::reply::with_status(
                warp::reply::json(&error_response),
                warp::http::StatusCode::INTERNAL_SERVER_ERROR,
            ))
        }
    }
}