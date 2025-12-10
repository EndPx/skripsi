mod models;
mod handlers;

use warp::Filter;

// CORS configuration
fn cors() -> warp::cors::Builder {
    warp::cors()
        .allow_any_origin()
        .allow_headers(vec!["content-type"])
        .allow_methods(vec!["GET", "POST", "PUT"])
}

// Database service filter
fn with_db(db: models::DatabaseService) -> impl Filter<Extract = (models::DatabaseService,), Error = std::convert::Infallible> + Clone {
    warp::any().map(move || db.clone())
}

#[tokio::main]
async fn main() -> Result<(), Box<dyn std::error::Error>> {
    // Initialize database connection pool from environment variables
    let db_service = models::DatabaseService::from_env().await?;

    // Category B: PostgreSQL Scenarios

    // Scenario 8: Simple Read (SELECT)
    let get_item = warp::path!("items" / String)
        .and(warp::get())
        .and(with_db(db_service.clone()))
        .and_then(handlers::get_item_handler);

    // Scenario 9: Complex Read (JOIN)
    let get_user_items = warp::path!("users" / String / "items")
        .and(warp::get())
        .and(with_db(db_service.clone()))
        .and_then(handlers::get_user_items_handler);

    // Scenario 10: Simple Write (INSERT)
    let create_item = warp::path("items")
        .and(warp::post())
        .and(warp::body::json::<models::CreateItemRequest>())
        .and(with_db(db_service.clone()))
        .and_then(handlers::create_item_handler);

    // Scenario 11: Bulk Write (Transaction)
    let bulk_logs = warp::path!("logs" / "bulk")
        .and(warp::post())
        .and(warp::body::json::<models::BulkLogRequest>())
        .and(with_db(db_service.clone()))
        .and_then(handlers::bulk_logs_handler);

    // Scenario 12: UPDATE Operation
    let update_items_batch = warp::path!("items" / "update-sql-batch")
        .and(warp::put())
        .and(warp::body::json::<models::UpdateRequest>())
        .and(with_db(db_service.clone()))
        .and_then(handlers::update_items_batch_handler);

    // Combine all routes
    let routes = get_item
        .or(get_user_items)
        .or(create_item)
        .or(bulk_logs)
        .or(update_items_batch)
        .with(cors());

    println!("PostgreSQL server starting on http://0.0.0.0:8080");

    warp::serve(routes).run(([0, 0, 0, 0], 8080)).await;

    Ok(())
}