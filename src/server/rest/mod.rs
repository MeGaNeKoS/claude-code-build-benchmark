pub mod accounts;
pub mod authentication;
pub mod comments;
pub mod json_body;
pub mod paging;
pub mod problem;
pub mod request_id;
pub mod sessions;
pub mod ticket_changes;
pub mod tickets;

use std::any::Any;
use std::sync::Arc;
use std::time::Duration;

use axum::BoxError;
use axum::Router;
use axum::error_handling::HandleErrorLayer;
use axum::extract::DefaultBodyLimit;
use axum::http::Request;
use axum::middleware::from_fn;
use axum::response::{IntoResponse, Response};
use tower::ServiceBuilder;
use tower::timeout::TimeoutLayer;
use tower::timeout::error::Elapsed;
use tower_http::catch_panic::CatchPanicLayer;
use tower_http::limit::RequestBodyLimitLayer;
use tower_http::request_id::{MakeRequestUuid, PropagateRequestIdLayer, SetRequestIdLayer};
use tower_http::trace::TraceLayer;
use tracing::{Span, error, info, info_span};

use problem::{AppError, INTERNAL_ERROR, SERVICE_UNAVAILABLE};
use request_id::request_id_of;

use crate::services::accounts::service::AccountService;
use crate::services::tickets::service::TicketService;

const MAX_REQUEST_BODY_BYTES: usize = 64 * 1024;
const REQUEST_TIMEOUT: Duration = Duration::from_secs(10);
const MAX_LOGGED_PATH_CHARS: usize = 256;
const MILLISECONDS_PER_SECOND: f64 = 1000.0;
const REQUEST_TOOK_TOO_LONG_DETAIL: &str = "The request took too long to complete.";
const PANIC_PAYLOAD_UNKNOWN: &str = "panic payload is not a string";

#[derive(Clone)]
pub struct RestState {
    pub accounts: Arc<AccountService>,
    pub tickets: Arc<TicketService>,
}

pub fn v1_routes(state: RestState) -> Router {
    Router::new().nest(
        "/v1",
        accounts::account_routes()
            .merge(sessions::session_routes())
            .merge(tickets::ticket_routes())
            .merge(comments::comment_routes())
            .merge(ticket_changes::ticket_change_routes())
            .with_state(state),
    )
}

pub fn build_router(routes: Router) -> Router {
    routes.layer(
        ServiceBuilder::new()
            .layer(from_fn(request_id::drop_unacceptable_request_id))
            .layer(SetRequestIdLayer::x_request_id(MakeRequestUuid))
            .layer(PropagateRequestIdLayer::x_request_id())
            .layer(
                TraceLayer::new_for_http()
                    .make_span_with(request_span)
                    .on_request(())
                    .on_response(log_response)
                    .on_failure(()),
            )
            .layer(from_fn(problem::render_error_responses))
            .layer(CatchPanicLayer::custom(handle_panic))
            .layer(HandleErrorLayer::new(handle_service_error))
            .layer(TimeoutLayer::new(REQUEST_TIMEOUT))
            .layer(RequestBodyLimitLayer::new(MAX_REQUEST_BODY_BYTES))
            .layer(DefaultBodyLimit::max(MAX_REQUEST_BODY_BYTES)),
    )
}

fn request_span<B>(request: &Request<B>) -> Span {
    let request_id = request_id_of(request.headers());
    let path = logged_path(request.uri().path());
    info_span!(
        "request",
        method = %request.method(),
        path = %path,
        request_id = request_id,
    )
}

fn logged_path(path: &str) -> String {
    path.chars().take(MAX_LOGGED_PATH_CHARS).collect()
}

fn log_response(response: &Response, latency: Duration, span: &Span) {
    let status = response.status().as_u16();
    let latency_ms = latency.as_secs_f64() * MILLISECONDS_PER_SECOND;
    info!(parent: span, status, latency_ms, "request finished");
}

fn handle_panic(panic: Box<dyn Any + Send + 'static>) -> Response {
    error!(panic = panic_message(panic.as_ref()), "handler panicked");
    INTERNAL_ERROR.error().into_response()
}

fn panic_message(panic: &(dyn Any + Send)) -> &str {
    if let Some(text) = panic.downcast_ref::<&str>() {
        text
    } else if let Some(text) = panic.downcast_ref::<String>() {
        text.as_str()
    } else {
        PANIC_PAYLOAD_UNKNOWN
    }
}

async fn handle_service_error(error: BoxError) -> AppError {
    if error.is::<Elapsed>() {
        return AppError::new(SERVICE_UNAVAILABLE, REQUEST_TOOK_TOO_LONG_DETAIL);
    }
    error!(%error, "service layer failed");
    INTERNAL_ERROR.error()
}
