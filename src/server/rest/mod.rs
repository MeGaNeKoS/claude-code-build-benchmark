use std::{
    any::Any,
    future::Future,
    pin::Pin,
    time::{Duration, Instant},
};

use axum::{
    Extension, Json, Router,
    body::Body,
    extract::State,
    http::{
        HeaderName, HeaderValue, Request, StatusCode,
        header::{ALLOW, CONTENT_TYPE, WWW_AUTHENTICATE},
    },
    middleware::{self, Next},
    response::{IntoResponse, Response},
    routing::get,
};
use serde::Serialize;
use tower_http::{catch_panic::CatchPanicLayer, limit::RequestBodyLimitLayer};
use uuid::Uuid;

const REQUEST_BODY_LIMIT_BYTES: usize = 64 * 1024;
const REQUEST_DEADLINE: Duration = Duration::from_secs(10);
const REQUEST_ID_HEADER: HeaderName = HeaderName::from_static("x-request-id");
const PROBLEM_CONTENT_TYPE: &str = "application/problem+json";

pub type ReadyProbeFuture = Pin<Box<dyn Future<Output = Result<(), String>> + Send>>;

#[derive(Clone)]
struct RestState<F> {
    ready_probe: F,
}

#[derive(Clone, Copy)]
struct RequestId(Uuid);

#[derive(Serialize)]
struct HealthResponse {
    status: &'static str,
}

#[derive(Serialize)]
struct ProblemFieldError {
    field: String,
    code: String,
    detail: String,
}

#[derive(Serialize)]
struct ProblemDetails {
    #[serde(rename = "type")]
    problem_type: &'static str,
    title: &'static str,
    status: u16,
    detail: &'static str,
    instance: String,
    code: &'static str,
    request_id: String,
    errors: Vec<ProblemFieldError>,
}

#[derive(Clone, Copy)]
struct ProblemCategory {
    code: &'static str,
    title: &'static str,
    status: StatusCode,
    problem_type: &'static str,
}

struct AppError {
    category: ProblemCategory,
    detail: &'static str,
}

const NOT_FOUND: ProblemCategory = ProblemCategory {
    code: "not_found",
    title: "Not found",
    status: StatusCode::NOT_FOUND,
    problem_type: "urn:ticket-desk:problem:not-found",
};
const METHOD_NOT_ALLOWED: ProblemCategory = ProblemCategory {
    code: "method_not_allowed",
    title: "Method not allowed",
    status: StatusCode::METHOD_NOT_ALLOWED,
    problem_type: "urn:ticket-desk:problem:method-not-allowed",
};
const BODY_TOO_LARGE: ProblemCategory = ProblemCategory {
    code: "body_too_large",
    title: "Body too large",
    status: StatusCode::PAYLOAD_TOO_LARGE,
    problem_type: "urn:ticket-desk:problem:body-too-large",
};
const STORAGE_UNAVAILABLE: ProblemCategory = ProblemCategory {
    code: "storage_unavailable",
    title: "Storage unavailable",
    status: StatusCode::SERVICE_UNAVAILABLE,
    problem_type: "urn:ticket-desk:problem:storage-unavailable",
};
const REQUEST_TIMEOUT: ProblemCategory = ProblemCategory {
    code: "request_timeout",
    title: "Request timeout",
    status: StatusCode::SERVICE_UNAVAILABLE,
    problem_type: "urn:ticket-desk:problem:request-timeout",
};
const INTERNAL_ERROR: ProblemCategory = ProblemCategory {
    code: "internal_error",
    title: "Internal error",
    status: StatusCode::INTERNAL_SERVER_ERROR,
    problem_type: "urn:ticket-desk:problem:internal-error",
};

pub fn router<F>(ready_probe: F) -> Router
where
    F: Fn() -> ReadyProbeFuture + Clone + Send + Sync + 'static,
{
    Router::new()
        .route("/health/live", get(health_live))
        .route("/health/ready", get(health_ready::<F>))
        .fallback(unmatched_route)
        .with_state(RestState { ready_probe })
        .layer(CatchPanicLayer::custom(panic_response))
        .layer(RequestBodyLimitLayer::new(REQUEST_BODY_LIMIT_BYTES))
        .layer(middleware::from_fn(request_deadline))
        .layer(middleware::from_fn(request_context))
}

async fn health_live() -> Json<HealthResponse> {
    Json(HealthResponse { status: "ok" })
}

async fn health_ready<F>(
    State(state): State<RestState<F>>,
    Extension(request_id): Extension<RequestId>,
) -> Response
where
    F: Fn() -> ReadyProbeFuture + Clone + Send + Sync + 'static,
{
    match (state.ready_probe)().await {
        Ok(()) => Json(HealthResponse { status: "ok" }).into_response(),
        Err(error) => {
            tracing::warn!(request_id = %request_id.0, error, "readiness database probe failed");
            format_problem(
                AppError {
                    category: STORAGE_UNAVAILABLE,
                    detail: "database probe failed",
                },
                request_id.0,
            )
        }
    }
}

async fn unmatched_route() -> StatusCode {
    StatusCode::NOT_FOUND
}

fn panic_response(error: Box<dyn Any + Send + 'static>) -> Response {
    let request_id = Uuid::new_v4();
    let payload_kind = if error.is::<String>() || error.is::<&'static str>() {
        "string"
    } else {
        "other"
    };
    tracing::error!(
        request_id = %request_id,
        payload_kind,
        cause = "request handler panicked",
        "request failed"
    );
    format_problem(
        AppError {
            category: INTERNAL_ERROR,
            detail: "internal server error",
        },
        request_id,
    )
}

async fn request_context(mut request: Request<Body>, next: Next) -> Response {
    let request_id = Uuid::new_v4();
    let method = request.method().clone();
    let route = route_template(request.uri().path());
    let started_at = Instant::now();
    request.extensions_mut().insert(RequestId(request_id));
    let mut response = normalize_framework_error(next.run(request).await, request_id);
    if !response.headers().contains_key(REQUEST_ID_HEADER) {
        response = response_with_request_id(response, request_id);
    }
    let logged_request_id = response
        .headers()
        .get(REQUEST_ID_HEADER)
        .and_then(|value| value.to_str().ok())
        .unwrap_or("unavailable");
    tracing::info!(
        request_id = logged_request_id,
        method = %method,
        route,
        status = response.status().as_u16(),
        duration_ms = %started_at.elapsed().as_millis(),
        "request completed"
    );
    response
}

async fn request_deadline(request: Request<Body>, next: Next) -> Response {
    let request_id = request
        .extensions()
        .get::<RequestId>()
        .map(|request_id| request_id.0)
        .unwrap_or_else(Uuid::new_v4);
    match tokio::time::timeout(REQUEST_DEADLINE, next.run(request)).await {
        Ok(response) => response,
        Err(_) => format_problem(
            AppError {
                category: REQUEST_TIMEOUT,
                detail: "request deadline exceeded",
            },
            request_id,
        ),
    }
}

fn normalize_framework_error(response: Response, request_id: Uuid) -> Response {
    let category = match response.status() {
        StatusCode::NOT_FOUND => Some((NOT_FOUND, "route not found")),
        StatusCode::METHOD_NOT_ALLOWED => Some((METHOD_NOT_ALLOWED, "method not allowed")),
        StatusCode::PAYLOAD_TOO_LARGE => Some((BODY_TOO_LARGE, "request body exceeds 64 KiB")),
        StatusCode::INTERNAL_SERVER_ERROR
            if response
                .headers()
                .get(CONTENT_TYPE)
                .and_then(|value| value.to_str().ok()).is_none_or(|value| value != PROBLEM_CONTENT_TYPE) =>
        {
            Some((INTERNAL_ERROR, "internal server error"))
        }
        _ => None,
    };
    let Some((category, detail)) = category else {
        return response;
    };
    let allowed_methods = response.headers().get(ALLOW).cloned();
    let mut problem = format_problem(AppError { category, detail }, request_id);
    if let Some(allowed_methods) = allowed_methods {
        problem.headers_mut().insert(ALLOW, allowed_methods);
    }
    problem
}

fn format_problem(error: AppError, request_id: Uuid) -> Response {
    let request_id_text = request_id.to_string();
    let details = ProblemDetails {
        problem_type: error.category.problem_type,
        title: error.category.title,
        status: error.category.status.as_u16(),
        detail: error.detail,
        instance: format!("/problems/{request_id_text}"),
        code: error.category.code,
        request_id: request_id_text,
        errors: Vec::new(),
    };
    let mut response = (error.category.status, Json(details)).into_response();
    response
        .headers_mut()
        .insert(CONTENT_TYPE, HeaderValue::from_static(PROBLEM_CONTENT_TYPE));
    response = response_with_request_id(response, request_id);
    if error.category.status == StatusCode::UNAUTHORIZED {
        response
            .headers_mut()
            .insert(WWW_AUTHENTICATE, HeaderValue::from_static("Bearer"));
    }
    response
}

fn response_with_request_id(mut response: Response, request_id: Uuid) -> Response {
    response.headers_mut().insert(
        REQUEST_ID_HEADER,
        HeaderValue::from_str(&request_id.to_string())
            .expect("a generated UUID is a valid HTTP header value"),
    );
    response
}

fn route_template(path: &str) -> &'static str {
    match path {
        "/health/live" => "/health/live",
        "/health/ready" => "/health/ready",
        _ => "unmatched",
    }
}
