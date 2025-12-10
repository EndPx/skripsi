use crate::services::RoutingService;
use warp::{Reply, Rejection};
use futures_util::StreamExt;
use tokio::fs::File;
use tokio::io::AsyncWriteExt;
use bytes::Buf;

pub async fn ping_handler() -> Result<impl Reply, Rejection> {
    let service = RoutingService::new();
    let response = service.generate_ping_response();
    Ok(warp::reply::json(&response))
}

pub async fn echo_handler(param: String) -> Result<impl Reply, Rejection> {
    let service = RoutingService::new();
    let response = service.generate_echo_response(param);
    Ok(warp::reply::json(&response))
}

pub async fn products_handler(
    params: std::collections::HashMap<String, String>
) -> Result<impl Reply, Rejection> {
    let service = RoutingService::new();
    let (category, min_price, max_price, sort_by, page, limit) = service.parse_query_params(&params);
    let response = service.generate_products(category, min_price, max_price, sort_by, page, limit);
    Ok(warp::reply::json(&response))
}

pub async fn simple_post_handler(
    json_data: serde_json::Value
) -> Result<impl Reply, Rejection> {
    let service = RoutingService::new();
    let response = service.process_post_json(json_data);
    Ok(warp::reply::json(&response))
}

pub async fn large_post_handler(
    json_data: serde_json::Value
) -> Result<impl Reply, Rejection> {
    let service = RoutingService::new();
    let response = service.process_post_json(json_data);
    Ok(warp::reply::json(&response))
}

pub async fn protected_handler() -> Result<impl Reply, Rejection> {
    let service = RoutingService::new();
    let response = service.generate_protected_response();
    Ok(warp::reply::json(&response))
}

pub async fn upload_handler(
    mut form: warp::multipart::FormData
) -> Result<impl Reply, Rejection> {
    let mut filename = "unknown".to_string();
    let mut size = 0u64;
    let mut content_type: Option<String> = None;

    while let Some(part) = form.next().await {
        if let Ok(mut field) = part {
            let field_name = field.name();
            if field_name == "file" {
                filename = field.filename()
                    .unwrap_or("unknown")
                    .to_string();
                content_type = field.content_type()
                    .map(|ct| ct.to_string());

                // Create uploads directory if it doesn't exist
                if let Err(_) = std::fs::create_dir_all("uploads") {
                    // If directory creation fails, continue without saving
                    break;
                }

                // Create file in uploads directory
                let file_path = format!("uploads/{}", filename);
                if let Ok(mut file) = File::create(&file_path).await {
                    let mut total_bytes = 0u64;

                    // Stream data to file using field.data()
                    while let Some(data_result) = field.data().await {
                        match data_result {
                            Ok(chunk) => {
                                let chunk_bytes = chunk.chunk();
                                if let Err(_) = file.write_all(chunk_bytes).await {
                                    // If write fails, stop streaming
                                    break;
                                }
                                total_bytes += chunk_bytes.len() as u64;
                            }
                            Err(_) => {
                                // If there's an error reading data, stop streaming
                                break;
                            }
                        }
                    }

                    // Close the file
                    let _ = file.flush().await;
                    size = total_bytes;
                }
                break;
            }
        }
    }

    let service = RoutingService::new();
    let response = service.generate_upload_response(filename, size, content_type);
    Ok(warp::reply::json(&response))
}