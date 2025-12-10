mod models;
mod handlers;

use handlers::*;

#[tokio::main]
async fn main() -> Result<(), Box<dyn std::error::Error>> {
    // Initialize database connection pool
    let db_service = models::DatabaseService::new().await?;

    // Health check endpoint
    let ping = warp::path("ping")
        .and(warp::get())
        .and(with_db(db_service.clone()))
        .and_then(ping_handler);

    // Category C: MySQL Scenarios

    // Scenario 13: Simple Read (SELECT)
    let get_item = warp::path!("items" / String)
        .and(warp::get())
        .and(with_db(db_service.clone()))
        .and_then(get_item_handler);

    // Scenario 14: Complex Read (JOIN)
    let get_user_items = warp::path!("users" / String / "items")
        .and(warp::get())
        .and(with_db(db_service.clone()))
        .and_then(get_user_items_handler);

    // Scenario 15: Simple Write (INSERT)
    let create_item = warp::path("items")
        .and(warp::post())
        .and(warp::body::json::<models::CreateItemRequest>())
        .and(with_db(db_service.clone()))
        .and_then(create_item_handler);

    // Scenario 16: Bulk Write (Transaction)
    let bulk_logs = warp::path!("logs" / "bulk")
        .and(warp::post())
        .and(warp::body::json::<models::BulkLogRequest>())
        .and(with_db(db_service.clone()))
        .and_then(bulk_logs_handler);

    // Scenario 17: UPDATE Operation
    let update_items_batch = warp::path!("items" / "update-sql-batch")
        .and(warp::put())
        .and(warp::body::json::<models::UpdateRequest>())
        .and(with_db(db_service.clone()))
        .and_then(update_items_batch_handler);

    // Combine all routes
    let routes = ping
        .or(get_item)
        .or(get_user_items)
        .or(create_item)
        .or(bulk_logs)
        .or(update_items_batch)
        .with(cors())
        .with(warp::log("mysql_api"));

    println!("MySQL server starting on http://0.0.0.0:8080");

    warp::serve(routes).run(([0, 0, 0, 0], 8080)).await;

    Ok(())
}
