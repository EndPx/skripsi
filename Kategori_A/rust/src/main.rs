mod models;
mod handlers;
mod middleware;

use std::fs;
use warp::Filter;

fn setup_routes() -> impl Filter<Extract = impl warp::Reply, Error = warp::Rejection> + Clone {
    // Scenario 1: Simple GET Request
    let ping = warp::path("ping")
        .and(warp::get())
        .and_then(handlers::ping_handler);

    // Scenario 2: GET with Path Parameter
    let echo = warp::path!("echo" / String)
        .and(warp::get())
        .and_then(handlers::echo_handler);

    // Scenario 3: GET with Query Parameters
    let products = warp::path("products")
        .and(warp::get())
        .and(warp::query::<std::collections::HashMap<String, String>>())
        .and_then(handlers::products_handler);

    // Scenario 4: Simple POST with JSON Body
    let simple_post = warp::path("simple-post")
        .and(warp::post())
        .and(warp::body::json::<serde_json::Value>())
        .and_then(handlers::simple_post_handler);

    // Scenario 5: Large POST with JSON Body
    let large_post = warp::path("large-post")
        .and(warp::post())
        .and(warp::body::json::<serde_json::Value>())
        .and_then(handlers::large_post_handler);

    // Scenario 6: Middleware Processing
    let protected = warp::path("protected")
        .and(warp::get())
        .and(middleware::with_auth())
        .and_then(handlers::protected_handler);

    // Scenario 7: File Upload (Multipart)
    let upload = warp::path("upload")
        .and(warp::post())
        .and(warp::multipart::form().max_length(100_000_000_000)) // 100MB limit
        .and_then(handlers::upload_handler);

    ping.or(echo)
        .or(products)
        .or(simple_post)
        .or(large_post)
        .or(protected)
        .or(upload)
}

#[tokio::main]
async fn main() {
    fs::create_dir_all("uploads").unwrap_or_default();

    let routes = setup_routes();
    let routes = routes.with(middleware::cors());

    println!("Server starting on http://0.0.0.0:8080");
    warp::serve(routes).run(([0, 0, 0, 0], 8080)).await;
}