use warp::{Filter, Rejection};

#[derive(Debug)]
pub struct AuthError;

impl warp::reject::Reject for AuthError {}

pub fn with_auth() -> impl Filter<Extract = (), Error = Rejection> + Clone {
    warp::header::optional::<String>("authorization")
        .and_then(|auth_header: Option<String>| async move {
            match auth_header {
                Some(header) if header == "Bearer valid-token-123" => Ok(()),
                _ => Err(warp::reject::custom(AuthError)),
            }
        })
        .untuple_one()
}

pub fn cors() -> warp::cors::Builder {
    warp::cors()
        .allow_any_origin()
        .allow_headers(vec!["authorization", "content-type"])
        .allow_methods(vec!["GET", "POST", "PUT", "DELETE"])
}