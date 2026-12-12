use std::{
    any::Any,
    collections::HashMap,
    future::Future,
    pin::Pin,
    sync::{Arc, Mutex},
    time::{Duration, Instant},
};

use axum::{
    Extension, Json, Router,
    body::{Body, to_bytes},
    extract::{FromRequestParts, State, rejection::JsonRejection},
    http::{
        HeaderName, HeaderValue, Request, StatusCode,
        header::{
            ALLOW, AUTHORIZATION, CACHE_CONTROL, CONTENT_TYPE, RETRY_AFTER, WWW_AUTHENTICATE,
        },
        request::Parts,
    },
    middleware::{self, Next},
    response::{IntoResponse, Response},
    routing::{delete, get, post},
};
use serde::{Deserialize, Serialize};
use tower_http::{catch_panic::CatchPanicLayer, limit::RequestBodyLimitLayer};
use uuid::Uuid;

mod tickets;

use crate::services::accounts::{
    AccountActor, AccountServiceError, AccountsService, Email, Password,
};
use crate::services::tickets::TicketsService;

const REQUEST_BODY_LIMIT_BYTES: usize = 64 * 1024;
const REQUEST_DEADLINE: Duration = Duration::from_secs(10);
const REQUEST_ID_HEADER: HeaderName = HeaderName::from_static("x-request-id");
const PROBLEM_CONTENT_TYPE: &str = "application/problem+json";

pub type ReadyProbeFuture = Pin<Box<dyn Future<Output = Result<(), String>> + Send>>;

#[derive(Clone)]
pub(super) struct RestState<F> {
    pub(super) ready_probe: F,
    pub(super) accounts: AccountsService,
    pub(super) tickets: TicketsService,
    credential_rate_limit: Arc<CredentialRateLimit>,
}

#[derive(Clone, Copy)]
pub(super) struct RequestId(pub(super) Uuid);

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

#[derive(Deserialize)]
#[serde(deny_unknown_fields)]
struct AccountCredentialsRequest {
    email: String,
    password: String,
}

#[derive(Serialize)]
struct SessionResponse {
    token: String,
    token_type: &'static str,
    expires_at: String,
}

#[derive(Clone)]
struct CredentialRateLimit {
    entries: Arc<Mutex<HashMap<String, CredentialRateWindow>>>,
}

struct CredentialRateWindow {
    started_at: Instant,
    attempts: u8,
}

#[derive(Clone, Copy)]
pub(super) struct AuthenticatedActor(pub(super) AccountActor);

#[derive(Clone)]
struct CurrentSessionDigest(crate::services::accounts::SessionTokenDigest);

const CREDENTIAL_WINDOW: Duration = Duration::from_secs(60);
const CREDENTIAL_ATTEMPT_LIMIT: u8 = 10;

impl Default for CredentialRateLimit {
    fn default() -> Self {
        Self {
            entries: Arc::new(Mutex::new(HashMap::new())),
        }
    }
}

impl CredentialRateLimit {
    fn record_attempt(&self, email: &Email) -> Result<(), u64> {
        let now = Instant::now();
        let mut entries = self
            .entries
            .lock()
            .expect("credential limiter lock poisoned");
        entries.retain(|_, window| now.duration_since(window.started_at) < CREDENTIAL_WINDOW);
        if entries.len() >= 10_000 && !entries.contains_key(email.as_str()) {
            return Err(CREDENTIAL_WINDOW.as_secs());
        }
        let window = entries
            .entry(email.as_str().to_owned())
            .or_insert(CredentialRateWindow {
                started_at: now,
                attempts: 0,
            });
        if window.attempts >= CREDENTIAL_ATTEMPT_LIMIT {
            return Err(CREDENTIAL_WINDOW
                .saturating_sub(now.duration_since(window.started_at))
                .as_secs()
                .max(1));
        }
        window.attempts += 1;
        Ok(())
    }
}

async fn sign_up<F>(
    State(state): State<RestState<F>>,
    Extension(request_id): Extension<RequestId>,
    payload: Result<Json<AccountCredentialsRequest>, JsonRejection>,
) -> Response
where
    F: Fn() -> ReadyProbeFuture + Clone + Send + Sync + 'static,
{
    let credentials = match credentials_payload(payload, request_id.0) {
        Ok(credentials) => credentials,
        Err(response) => return response,
    };
    let (email, password) = match validate_credentials(credentials, request_id.0) {
        Ok(values) => values,
        Err(response) => return response,
    };
    if let Err(retry_after) = state.credential_rate_limit.record_attempt(&email) {
        return format_problem(
            AppError {
                category: RATE_LIMITED,
                detail: "credential attempt limit exceeded",
                retry_after_seconds: Some(retry_after),
            },
            request_id.0,
        );
    }
    match state.accounts.sign_up(email, password).await {
        Ok(()) => StatusCode::NO_CONTENT.into_response(),
        Err(error) => account_service_problem(error, request_id.0),
    }
}

async fn sign_in<F>(
    State(state): State<RestState<F>>,
    Extension(request_id): Extension<RequestId>,
    payload: Result<Json<AccountCredentialsRequest>, JsonRejection>,
) -> Response
where
    F: Fn() -> ReadyProbeFuture + Clone + Send + Sync + 'static,
{
    let credentials = match credentials_payload(payload, request_id.0) {
        Ok(credentials) => credentials,
        Err(response) => return response,
    };
    let (email, password) = match validate_credentials(credentials, request_id.0) {
        Ok(values) => values,
        Err(response) => return response,
    };
    if let Err(retry_after) = state.credential_rate_limit.record_attempt(&email) {
        return format_problem(
            AppError {
                category: RATE_LIMITED,
                detail: "credential attempt limit exceeded",
                retry_after_seconds: Some(retry_after),
            },
            request_id.0,
        );
    }
    match state.accounts.sign_in(email, password).await {
        Ok(grant) => session_response(grant, request_id.0),
        Err(error) => account_service_problem(error, request_id.0),
    }
}

async fn sign_out<F>(
    State(state): State<RestState<F>>,
    Extension(request_id): Extension<RequestId>,
    actor: AuthenticatedActor,
    Extension(digest): Extension<CurrentSessionDigest>,
    request: Request<Body>,
) -> Response
where
    F: Fn() -> ReadyProbeFuture + Clone + Send + Sync + 'static,
{
    let _ = actor.0;
    let body = match to_bytes(request.into_body(), REQUEST_BODY_LIMIT_BYTES).await {
        Ok(body) => body,
        Err(_) => {
            return format_problem(
                AppError {
                    category: REQUEST_INVALID,
                    detail: "request body must be empty",
                    retry_after_seconds: None,
                },
                request_id.0,
            );
        }
    };
    if !body.is_empty() {
        return format_problem(
            AppError {
                category: REQUEST_INVALID,
                detail: "request body must be empty",
                retry_after_seconds: None,
            },
            request_id.0,
        );
    }
    match state.accounts.sign_out(&digest.0).await {
        Ok(()) => StatusCode::NO_CONTENT.into_response(),
        Err(error) => account_service_problem(error, request_id.0),
    }
}

fn credentials_payload(
    payload: Result<Json<AccountCredentialsRequest>, JsonRejection>,
    request_id: Uuid,
) -> Result<AccountCredentialsRequest, Response> {
    match payload {
        Ok(Json(credentials)) => Ok(credentials),
        Err(rejection) if rejection.status() == StatusCode::UNSUPPORTED_MEDIA_TYPE => {
            Err(format_problem(
                AppError {
                    category: UNSUPPORTED_MEDIA_TYPE,
                    detail: "content type must be application/json",
                    retry_after_seconds: None,
                },
                request_id,
            ))
        }
        Err(_) => Err(format_problem(
            AppError {
                category: REQUEST_INVALID,
                detail: "request body is invalid",
                retry_after_seconds: None,
            },
            request_id,
        )),
    }
}

fn validate_credentials(
    credentials: AccountCredentialsRequest,
    request_id: Uuid,
) -> Result<(Email, Password), Response> {
    let email = Email::parse(&credentials.email).map_err(|_| {
        format_problem(
            AppError {
                category: REQUEST_INVALID,
                detail: "email address is invalid",
                retry_after_seconds: None,
            },
            request_id,
        )
    })?;
    let password = Password::parse(credentials.password).map_err(|_| {
        format_problem(
            AppError {
                category: REQUEST_INVALID,
                detail: "password length is invalid",
                retry_after_seconds: None,
            },
            request_id,
        )
    })?;
    Ok((email, password))
}

fn session_response(grant: crate::services::accounts::SessionGrant, request_id: Uuid) -> Response {
    let timestamp = time::OffsetDateTime::from_unix_timestamp_nanos(
        i128::from(grant.expires_at.as_i64()) * 1_000_000,
    )
    .map_err(|error| error.to_string())
    .and_then(|value| {
        value
            .format(&time::format_description::well_known::Rfc3339)
            .map_err(|error| error.to_string())
    });
    let Ok(expires_at) = timestamp else {
        return format_problem(
            AppError {
                category: INTERNAL_ERROR,
                detail: "internal server error",
                retry_after_seconds: None,
            },
            request_id,
        );
    };
    let mut response = Json(SessionResponse {
        token: grant.token.expose().to_owned(),
        token_type: "Bearer",
        expires_at,
    })
    .into_response();
    response
        .headers_mut()
        .insert(CACHE_CONTROL, HeaderValue::from_static("no-store"));
    response_with_request_id(response, request_id)
}

fn account_service_problem(error: AccountServiceError, request_id: Uuid) -> Response {
    let (category, detail) = match error {
        AccountServiceError::InvalidCredentials => {
            (INVALID_CREDENTIALS, "email or password is invalid")
        }
        AccountServiceError::AuthorizationInvalid => {
            (AUTHORIZATION_INVALID, "bearer authorization is invalid")
        }
        AccountServiceError::PasswordCapacity => (RATE_LIMITED, "credential service is busy"),
        AccountServiceError::StorageUnavailable
        | AccountServiceError::CredentialsUnavailable
        | AccountServiceError::ClockUnavailable => {
            (STORAGE_UNAVAILABLE, "account service is unavailable")
        }
        AccountServiceError::StoredDataInvalid => {
            (INTERNAL_ERROR, "stored account data is invalid")
        }
        AccountServiceError::InvalidAgentConfiguration
        | AccountServiceError::AgentEmailChanged
        | AccountServiceError::AgentEmailCollision
        | AccountServiceError::AgentChangedDuringReconciliation => {
            (INTERNAL_ERROR, "account service is unavailable")
        }
    };
    format_problem(
        AppError {
            category,
            detail,
            retry_after_seconds: (category.status == StatusCode::TOO_MANY_REQUESTS).then_some(1),
        },
        request_id,
    )
}

impl<F> FromRequestParts<RestState<F>> for AuthenticatedActor
where
    F: Send + Sync,
{
    type Rejection = Response;

    async fn from_request_parts(
        parts: &mut Parts,
        state: &RestState<F>,
    ) -> Result<Self, Self::Rejection> {
        let request_id = parts
            .extensions
            .get::<RequestId>()
            .map(|value| value.0)
            .unwrap_or_else(Uuid::new_v4);
        let Some(authorization) = parts.headers.get(AUTHORIZATION) else {
            return Err(format_problem(
                AppError {
                    category: AUTHORIZATION_REQUIRED,
                    detail: "bearer authorization is required",
                    retry_after_seconds: None,
                },
                request_id,
            ));
        };
        let authorization = authorization.to_str().unwrap_or_default();
        let Some(token) = authorization.strip_prefix("Bearer ") else {
            return Err(format_problem(
                AppError {
                    category: AUTHORIZATION_INVALID,
                    detail: "bearer authorization is invalid",
                    retry_after_seconds: None,
                },
                request_id,
            ));
        };
        match state.accounts.authenticate(token).await {
            Ok(session) => {
                parts
                    .extensions
                    .insert(CurrentSessionDigest(session.digest));
                Ok(Self(session.actor))
            }
            Err(error) => Err(account_service_problem(error, request_id)),
        }
    }
}

#[derive(Clone, Copy)]
pub(super) struct ProblemCategory {
    pub(super) code: &'static str,
    pub(super) title: &'static str,
    pub(super) status: StatusCode,
    pub(super) problem_type: &'static str,
}

pub(super) struct AppError {
    pub(super) category: ProblemCategory,
    pub(super) detail: &'static str,
    pub(super) retry_after_seconds: Option<u64>,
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
const REQUEST_INVALID: ProblemCategory = ProblemCategory {
    code: "request_invalid",
    title: "Invalid request",
    status: StatusCode::BAD_REQUEST,
    problem_type: "urn:ticket-desk:problem:request-invalid",
};
const INVALID_CREDENTIALS: ProblemCategory = ProblemCategory {
    code: "invalid_credentials",
    title: "Invalid credentials",
    status: StatusCode::UNAUTHORIZED,
    problem_type: "urn:ticket-desk:problem:invalid-credentials",
};
const AUTHORIZATION_REQUIRED: ProblemCategory = ProblemCategory {
    code: "authorization_required",
    title: "Authorization required",
    status: StatusCode::UNAUTHORIZED,
    problem_type: "urn:ticket-desk:problem:authorization-required",
};
const AUTHORIZATION_INVALID: ProblemCategory = ProblemCategory {
    code: "authorization_invalid",
    title: "Authorization invalid",
    status: StatusCode::UNAUTHORIZED,
    problem_type: "urn:ticket-desk:problem:authorization-invalid",
};
const RATE_LIMITED: ProblemCategory = ProblemCategory {
    code: "rate_limited",
    title: "Too many requests",
    status: StatusCode::TOO_MANY_REQUESTS,
    problem_type: "urn:ticket-desk:problem:rate-limited",
};
const UNSUPPORTED_MEDIA_TYPE: ProblemCategory = ProblemCategory {
    code: "unsupported_media_type",
    title: "Unsupported media type",
    status: StatusCode::UNSUPPORTED_MEDIA_TYPE,
    problem_type: "urn:ticket-desk:problem:unsupported-media-type",
};
pub(super) const PERMISSION_REQUIRED: ProblemCategory = ProblemCategory {
    code: "permission_required",
    title: "Permission required",
    status: StatusCode::FORBIDDEN,
    problem_type: "urn:ticket-desk:problem:permission-required",
};
pub(super) const TICKET_CLOSED: ProblemCategory = ProblemCategory {
    code: "ticket_closed",
    title: "Ticket closed",
    status: StatusCode::CONFLICT,
    problem_type: "urn:ticket-desk:problem:ticket-closed",
};
pub(super) const TICKET_NOT_OPEN: ProblemCategory = ProblemCategory {
    code: "ticket_not_open",
    title: "Ticket not open",
    status: StatusCode::CONFLICT,
    problem_type: "urn:ticket-desk:problem:ticket-not-open",
};
pub(super) const TICKET_NOT_IN_PROGRESS: ProblemCategory = ProblemCategory {
    code: "ticket_not_in_progress",
    title: "Ticket not in progress",
    status: StatusCode::CONFLICT,
    problem_type: "urn:ticket-desk:problem:ticket-not-in-progress",
};
pub(super) const TICKET_NOT_RESOLVED: ProblemCategory = ProblemCategory {
    code: "ticket_not_resolved",
    title: "Ticket not resolved",
    status: StatusCode::CONFLICT,
    problem_type: "urn:ticket-desk:problem:ticket-not-resolved",
};
pub(super) const IDEMPOTENCY_CONFLICT: ProblemCategory = ProblemCategory {
    code: "idempotency_conflict",
    title: "Idempotency conflict",
    status: StatusCode::CONFLICT,
    problem_type: "urn:ticket-desk:problem:idempotency-conflict",
};

pub fn router<F>(
    ready_probe: F,
    accounts: AccountsService,
    tickets_service: TicketsService,
) -> Router
where
    F: Fn() -> ReadyProbeFuture + Clone + Send + Sync + 'static,
{
    Router::new()
        .route("/health/live", get(health_live))
        .route("/health/ready", get(health_ready::<F>))
        .route("/api/v1/accounts", post(sign_up::<F>))
        .route("/api/v1/sessions", post(sign_in::<F>))
        .route("/api/v1/sessions/current", delete(sign_out::<F>))
        .merge(tickets::routes::<F>())
        .fallback(unmatched_route)
        .with_state(RestState {
            ready_probe,
            accounts,
            tickets: tickets_service,
            credential_rate_limit: Arc::new(CredentialRateLimit::default()),
        })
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
                    retry_after_seconds: None,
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
            retry_after_seconds: None,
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
    if route.starts_with("/api/v1/") {
        response
            .headers_mut()
            .insert(CACHE_CONTROL, HeaderValue::from_static("no-store"));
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
                retry_after_seconds: None,
            },
            request_id,
        ),
    }
}

fn normalize_framework_error(response: Response, request_id: Uuid) -> Response {
    if response
        .headers()
        .get(CONTENT_TYPE)
        .and_then(|value| value.to_str().ok())
        .is_some_and(|value| value == PROBLEM_CONTENT_TYPE)
    {
        return response;
    }
    let category = match response.status() {
        StatusCode::NOT_FOUND => Some((NOT_FOUND, "route not found")),
        StatusCode::METHOD_NOT_ALLOWED => Some((METHOD_NOT_ALLOWED, "method not allowed")),
        StatusCode::PAYLOAD_TOO_LARGE => Some((BODY_TOO_LARGE, "request body exceeds 64 KiB")),
        StatusCode::INTERNAL_SERVER_ERROR
            if response
                .headers()
                .get(CONTENT_TYPE)
                .and_then(|value| value.to_str().ok())
                .is_none_or(|value| value != PROBLEM_CONTENT_TYPE) =>
        {
            Some((INTERNAL_ERROR, "internal server error"))
        }
        _ => None,
    };
    let Some((category, detail)) = category else {
        return response;
    };
    let allowed_methods = response.headers().get(ALLOW).cloned();
    let mut problem = format_problem(
        AppError {
            category,
            detail,
            retry_after_seconds: None,
        },
        request_id,
    );
    if let Some(allowed_methods) = allowed_methods {
        problem.headers_mut().insert(ALLOW, allowed_methods);
    }
    problem
}

pub(super) fn format_problem(error: AppError, request_id: Uuid) -> Response {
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
    if let Some(seconds) = error.retry_after_seconds {
        response.headers_mut().insert(
            RETRY_AFTER,
            HeaderValue::from_str(&seconds.to_string())
                .expect("a positive retry duration is a valid HTTP header value"),
        );
    }
    response
}

pub(super) fn format_timestamp(timestamp: crate::pkg::clock::UtcMillis) -> Result<String, ()> {
    time::OffsetDateTime::from_unix_timestamp_nanos(i128::from(timestamp.as_i64()) * 1_000_000)
        .map_err(|_| ())?
        .format(&time::format_description::well_known::Rfc3339)
        .map_err(|_| ())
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
        "/api/v1/accounts" => "/api/v1/accounts",
        "/api/v1/sessions" => "/api/v1/sessions",
        "/api/v1/sessions/current" => "/api/v1/sessions/current",
        _ => match path.strip_prefix("/api/v1/tickets/") {
            Some(path) if !path.contains('/') => "/api/v1/tickets/{ticket_id}",
            Some(path) if path.ends_with("/comments") => "/api/v1/tickets/{ticket_id}/comments",
            Some(path) if path.ends_with("/take") => "/api/v1/tickets/{ticket_id}/take",
            Some(path) if path.ends_with("/resolve") => "/api/v1/tickets/{ticket_id}/resolve",
            Some(path) if path.ends_with("/reopen") => "/api/v1/tickets/{ticket_id}/reopen",
            _ => "unmatched",
        },
    }
}
