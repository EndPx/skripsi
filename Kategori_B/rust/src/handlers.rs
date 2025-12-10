use crate::models::*;
use warp::{Reply, Rejection};

// Scenario 8: Simple Read (SELECT) - GET /items/{id}
pub async fn get_item_handler(
    id: String,
    db: DatabaseService,
) -> Result<impl Reply, Rejection> {
    match db.get_item(&id).await {
        Ok(item) => Ok(warp::reply::with_status(
            warp::reply::json(&item),
            warp::http::StatusCode::OK,
        )),
        Err(_) => Ok(warp::reply::with_status(
            warp::reply::json(&serde_json::json!({"error": "Item not found"})),
            warp::http::StatusCode::NOT_FOUND,
        )),
    }
}

// Scenario 9: Complex Read (JOIN) - GET /users/{id}/items
pub async fn get_user_items_handler(
    user_id: String,
    db: DatabaseService,
) -> Result<impl Reply, Rejection> {
    match db.get_user_with_items(&user_id).await {
        Ok(user_items) => Ok(warp::reply::with_status(
            warp::reply::json(&user_items),
            warp::http::StatusCode::OK,
        )),
        Err(_) => Ok(warp::reply::with_status(
            warp::reply::json(&serde_json::json!({"error": "User or items not found"})),
            warp::http::StatusCode::NOT_FOUND,
        )),
    }
}

// Scenario 10: Simple Write (INSERT) - POST /items
pub async fn create_item_handler(
    request: CreateItemRequest,
    db: DatabaseService,
) -> Result<impl Reply, Rejection> {
    match db.create_item(request).await {
        Ok(item) => Ok(warp::reply::with_status(
            warp::reply::json(&item),
            warp::http::StatusCode::CREATED,
        )),
        Err(_) => Ok(warp::reply::with_status(
            warp::reply::json(&serde_json::json!({"error": "Failed to create item"})),
            warp::http::StatusCode::INTERNAL_SERVER_ERROR,
        )),
    }
}

// Scenario 11: Bulk Write (Transaction) - POST /logs/bulk
pub async fn bulk_logs_handler(
    request: BulkLogRequest,
    db: DatabaseService,
) -> Result<impl Reply, Rejection> {
    match db.bulk_logs(request).await {
        Ok(response) => Ok(warp::reply::with_status(
            warp::reply::json(&response),
            warp::http::StatusCode::CREATED,
        )),
        Err(_) => Ok(warp::reply::with_status(
            warp::reply::json(&serde_json::json!({"error": "Failed to insert bulk logs"})),
            warp::http::StatusCode::INTERNAL_SERVER_ERROR,
        )),
    }
}

// Scenario 12: UPDATE Operation - PUT /items/update-sql-batch
pub async fn update_items_batch_handler(
    request: UpdateRequest,
    db: DatabaseService,
) -> Result<impl Reply, Rejection> {
    match db.update_items_batch(request).await {
        Ok(response) => Ok(warp::reply::with_status(
            warp::reply::json(&response),
            warp::http::StatusCode::OK,
        )),
        Err(_) => Ok(warp::reply::with_status(
            warp::reply::json(&serde_json::json!({"error": "Failed to update items"})),
            warp::http::StatusCode::INTERNAL_SERVER_ERROR,
        )),
    }
}