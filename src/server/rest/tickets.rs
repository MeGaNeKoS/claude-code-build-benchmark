use axum::{
    Extension, Json, Router,
    body::{Body, to_bytes},
    extract::{
        Query, State,
        rejection::{JsonRejection, QueryRejection},
    },
    http::{HeaderMap, HeaderValue, Request, StatusCode, header::LOCATION},
    response::{IntoResponse, Response},
    routing::{get, post},
};
use serde::{Deserialize, Serialize};
use uuid::Uuid;

use crate::services::tickets::{
    CommentBody, CommentPage, CommentRecord, IdempotencyKey, PageCursor, TicketDescription,
    TicketId, TicketPage, TicketServiceError, TicketTitle, TicketValueError, TicketView,
};

use super::{
    AppError, AuthenticatedActor, BODY_TOO_LARGE, IDEMPOTENCY_CONFLICT, NOT_FOUND,
    PERMISSION_REQUIRED, REQUEST_BODY_LIMIT_BYTES, REQUEST_INVALID, RequestId, RestState,
    STORAGE_UNAVAILABLE, TICKET_CLOSED, TICKET_NOT_IN_PROGRESS, TICKET_NOT_OPEN,
    TICKET_NOT_RESOLVED, format_problem, format_timestamp,
};

const DEFAULT_PAGE_LIMIT: u16 = 25;
const MAXIMUM_PAGE_LIMIT: u16 = 100;

#[derive(Deserialize)]
#[serde(deny_unknown_fields)]
struct CreateTicketRequest {
    title: String,
    description: String,
}

#[derive(Deserialize)]
#[serde(deny_unknown_fields)]
struct CreateCommentRequest {
    body: String,
}

#[derive(Deserialize)]
#[serde(deny_unknown_fields)]
struct PaginationQuery {
    limit: Option<u16>,
    cursor: Option<String>,
}

#[derive(Serialize)]
struct TicketResponse {
    id: String,
    owner_id: String,
    title: String,
    description: String,
    status: &'static str,
    assignee_id: Option<String>,
    created_at: String,
    updated_at: String,
    resolved_at: Option<String>,
    closed_at: Option<String>,
}

#[derive(Serialize)]
struct CommentResponse {
    id: String,
    ticket_id: String,
    author_id: String,
    body: String,
    created_at: String,
}

#[derive(Serialize)]
struct TicketPageResponse {
    items: Vec<TicketResponse>,
    next_cursor: Option<String>,
}

#[derive(Serialize)]
struct CommentPageResponse {
    items: Vec<CommentResponse>,
    next_cursor: Option<String>,
}

pub(super) fn routes<F>() -> Router<RestState<F>>
where
    F: Fn() -> super::ReadyProbeFuture + Clone + Send + Sync + 'static,
{
    Router::new()
        .route(
            "/api/v1/tickets",
            post(create_ticket::<F>).get(list_tickets::<F>),
        )
        .route("/api/v1/tickets/{ticket_id}", get(get_ticket::<F>))
        .route(
            "/api/v1/tickets/{ticket_id}/comments",
            post(create_comment::<F>).get(list_comments::<F>),
        )
        .route("/api/v1/tickets/{ticket_id}/take", post(take_ticket::<F>))
        .route(
            "/api/v1/tickets/{ticket_id}/resolve",
            post(resolve_ticket::<F>),
        )
        .route(
            "/api/v1/tickets/{ticket_id}/reopen",
            post(reopen_ticket::<F>),
        )
}

async fn create_ticket<F>(
    State(state): State<RestState<F>>,
    Extension(request_id): Extension<RequestId>,
    actor: AuthenticatedActor,
    headers: HeaderMap,
    payload: Result<Json<CreateTicketRequest>, JsonRejection>,
) -> Response
where
    F: Fn() -> super::ReadyProbeFuture + Clone + Send + Sync + 'static,
{
    let key = match request_key(&headers, request_id.0) {
        Ok(key) => key,
        Err(response) => return response,
    };
    let request = match json_payload(payload, request_id.0) {
        Ok(request) => request,
        Err(response) => return response,
    };
    let title = match TicketTitle::parse(&request.title) {
        Ok(title) => title,
        Err(error) => return ticket_value_problem(error, request_id.0),
    };
    let description = match TicketDescription::parse(&request.description) {
        Ok(description) => description,
        Err(error) => return ticket_value_problem(error, request_id.0),
    };
    match state
        .tickets
        .create_ticket(actor.0, title, description, key)
        .await
    {
        Ok((ticket, replayed)) => {
            let location = format!("/api/v1/tickets/{}", ticket.record.id.as_uuid());
            let response = ticket_response(ticket, request_id.0);
            match response {
                Ok(response) => {
                    let status = if replayed {
                        StatusCode::OK
                    } else {
                        StatusCode::CREATED
                    };
                    let mut response = (status, Json(response)).into_response();
                    response.headers_mut().insert(
                        LOCATION,
                        HeaderValue::from_str(&location)
                            .expect("ticket UUID creates a valid Location header"),
                    );
                    response
                }
                Err(response) => response,
            }
        }
        Err(error) => ticket_service_problem(error, request_id.0),
    }
}

async fn list_tickets<F>(
    State(state): State<RestState<F>>,
    Extension(request_id): Extension<RequestId>,
    actor: AuthenticatedActor,
    query: Result<Query<PaginationQuery>, QueryRejection>,
) -> Response
where
    F: Fn() -> super::ReadyProbeFuture + Clone + Send + Sync + 'static,
{
    let (limit, cursor) = match pagination(query, request_id.0) {
        Ok(query) => query,
        Err(response) => return response,
    };
    match state.tickets.list_tickets(actor.0, cursor, limit).await {
        Ok(page) => ticket_page_response(page, request_id.0),
        Err(error) => ticket_service_problem(error, request_id.0),
    }
}

async fn get_ticket<F>(
    State(state): State<RestState<F>>,
    Extension(request_id): Extension<RequestId>,
    actor: AuthenticatedActor,
    axum::extract::Path(raw_ticket_id): axum::extract::Path<String>,
) -> Response
where
    F: Fn() -> super::ReadyProbeFuture + Clone + Send + Sync + 'static,
{
    let ticket_id = match ticket_id(&raw_ticket_id) {
        Ok(ticket_id) => ticket_id,
        Err(error) => return ticket_value_problem(error, request_id.0),
    };
    match state.tickets.get_ticket(actor.0, ticket_id).await {
        Ok(ticket) => ticket_response(ticket, request_id.0)
            .map(|response| Json(response).into_response())
            .unwrap_or_else(|response| response),
        Err(error) => ticket_service_problem(error, request_id.0),
    }
}

async fn list_comments<F>(
    State(state): State<RestState<F>>,
    Extension(request_id): Extension<RequestId>,
    actor: AuthenticatedActor,
    axum::extract::Path(raw_ticket_id): axum::extract::Path<String>,
    query: Result<Query<PaginationQuery>, QueryRejection>,
) -> Response
where
    F: Fn() -> super::ReadyProbeFuture + Clone + Send + Sync + 'static,
{
    let ticket_id = match ticket_id(&raw_ticket_id) {
        Ok(ticket_id) => ticket_id,
        Err(error) => return ticket_value_problem(error, request_id.0),
    };
    let (limit, cursor) = match pagination(query, request_id.0) {
        Ok(query) => query,
        Err(response) => return response,
    };
    match state
        .tickets
        .list_comments(actor.0, ticket_id, cursor, limit)
        .await
    {
        Ok(page) => comment_page_response(page, request_id.0),
        Err(error) => ticket_service_problem(error, request_id.0),
    }
}

async fn create_comment<F>(
    State(state): State<RestState<F>>,
    Extension(request_id): Extension<RequestId>,
    actor: AuthenticatedActor,
    axum::extract::Path(raw_ticket_id): axum::extract::Path<String>,
    headers: HeaderMap,
    payload: Result<Json<CreateCommentRequest>, JsonRejection>,
) -> Response
where
    F: Fn() -> super::ReadyProbeFuture + Clone + Send + Sync + 'static,
{
    let ticket_id = match ticket_id(&raw_ticket_id) {
        Ok(ticket_id) => ticket_id,
        Err(error) => return ticket_value_problem(error, request_id.0),
    };
    let key = match request_key(&headers, request_id.0) {
        Ok(key) => key,
        Err(response) => return response,
    };
    let request = match json_payload(payload, request_id.0) {
        Ok(request) => request,
        Err(response) => return response,
    };
    let body = match CommentBody::parse(&request.body) {
        Ok(body) => body,
        Err(error) => return ticket_value_problem(error, request_id.0),
    };
    match state
        .tickets
        .create_comment(actor.0, ticket_id, body, key)
        .await
    {
        Ok((comment, replayed)) => {
            let response = match comment_response(comment, request_id.0) {
                Ok(response) => response,
                Err(response) => return response,
            };
            let status = if replayed {
                StatusCode::OK
            } else {
                StatusCode::CREATED
            };
            (status, Json(response)).into_response()
        }
        Err(error) => ticket_service_problem(error, request_id.0),
    }
}

async fn take_ticket<F>(
    State(state): State<RestState<F>>,
    Extension(request_id): Extension<RequestId>,
    actor: AuthenticatedActor,
    axum::extract::Path(raw_ticket_id): axum::extract::Path<String>,
    request: Request<Body>,
) -> Response
where
    F: Fn() -> super::ReadyProbeFuture + Clone + Send + Sync + 'static,
{
    if let Some(response) = empty_action_body(request, request_id.0).await {
        return response;
    }
    let ticket_id = match ticket_id(&raw_ticket_id) {
        Ok(ticket_id) => ticket_id,
        Err(error) => return ticket_value_problem(error, request_id.0),
    };
    match state.tickets.take_ticket(actor.0, ticket_id).await {
        Ok(ticket) => ticket_response(ticket, request_id.0)
            .map(|response| Json(response).into_response())
            .unwrap_or_else(|response| response),
        Err(error) => ticket_service_problem(error, request_id.0),
    }
}

async fn resolve_ticket<F>(
    State(state): State<RestState<F>>,
    Extension(request_id): Extension<RequestId>,
    actor: AuthenticatedActor,
    axum::extract::Path(raw_ticket_id): axum::extract::Path<String>,
    request: Request<Body>,
) -> Response
where
    F: Fn() -> super::ReadyProbeFuture + Clone + Send + Sync + 'static,
{
    if let Some(response) = empty_action_body(request, request_id.0).await {
        return response;
    }
    let ticket_id = match ticket_id(&raw_ticket_id) {
        Ok(ticket_id) => ticket_id,
        Err(error) => return ticket_value_problem(error, request_id.0),
    };
    match state.tickets.resolve_ticket(actor.0, ticket_id).await {
        Ok(ticket) => ticket_response(ticket, request_id.0)
            .map(|response| Json(response).into_response())
            .unwrap_or_else(|response| response),
        Err(error) => ticket_service_problem(error, request_id.0),
    }
}

async fn reopen_ticket<F>(
    State(state): State<RestState<F>>,
    Extension(request_id): Extension<RequestId>,
    actor: AuthenticatedActor,
    axum::extract::Path(raw_ticket_id): axum::extract::Path<String>,
    request: Request<Body>,
) -> Response
where
    F: Fn() -> super::ReadyProbeFuture + Clone + Send + Sync + 'static,
{
    if let Some(response) = empty_action_body(request, request_id.0).await {
        return response;
    }
    let ticket_id = match ticket_id(&raw_ticket_id) {
        Ok(ticket_id) => ticket_id,
        Err(error) => return ticket_value_problem(error, request_id.0),
    };
    match state.tickets.reopen_ticket(actor.0, ticket_id).await {
        Ok(ticket) => ticket_response(ticket, request_id.0)
            .map(|response| Json(response).into_response())
            .unwrap_or_else(|response| response),
        Err(error) => ticket_service_problem(error, request_id.0),
    }
}

async fn empty_action_body(request: Request<Body>, request_id: Uuid) -> Option<Response> {
    let body = match to_bytes(request.into_body(), REQUEST_BODY_LIMIT_BYTES).await {
        Ok(body) => body,
        Err(_) => {
            return Some(format_problem(
                AppError {
                    category: BODY_TOO_LARGE,
                    detail: "request body exceeds 64 KiB",
                    retry_after_seconds: None,
                },
                request_id,
            ));
        }
    };
    if body.is_empty() {
        None
    } else {
        Some(format_problem(
            AppError {
                category: REQUEST_INVALID,
                detail: "action request body must be empty",
                retry_after_seconds: None,
            },
            request_id,
        ))
    }
}

fn json_payload<T>(
    payload: Result<Json<T>, JsonRejection>,
    request_id: Uuid,
) -> Result<T, Response> {
    match payload {
        Ok(Json(payload)) => Ok(payload),
        Err(rejection) if rejection.status() == StatusCode::UNSUPPORTED_MEDIA_TYPE => {
            Err(format_problem(
                AppError {
                    category: super::UNSUPPORTED_MEDIA_TYPE,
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

fn request_key(headers: &HeaderMap, request_id: Uuid) -> Result<IdempotencyKey, Response> {
    let Some(value) = headers.get("idempotency-key") else {
        return Err(format_problem(
            AppError {
                category: REQUEST_INVALID,
                detail: "idempotency key is required",
                retry_after_seconds: None,
            },
            request_id,
        ));
    };
    let value = value.to_str().map_err(|_| {
        format_problem(
            AppError {
                category: REQUEST_INVALID,
                detail: "idempotency key is invalid",
                retry_after_seconds: None,
            },
            request_id,
        )
    })?;
    IdempotencyKey::parse(value).map_err(|_| {
        format_problem(
            AppError {
                category: REQUEST_INVALID,
                detail: "idempotency key is invalid",
                retry_after_seconds: None,
            },
            request_id,
        )
    })
}

fn pagination(
    query: Result<Query<PaginationQuery>, QueryRejection>,
    request_id: Uuid,
) -> Result<(u16, Option<PageCursor>), Response> {
    let Query(query) = query.map_err(|_| {
        format_problem(
            AppError {
                category: REQUEST_INVALID,
                detail: "pagination query is invalid",
                retry_after_seconds: None,
            },
            request_id,
        )
    })?;
    let limit = query.limit.unwrap_or(DEFAULT_PAGE_LIMIT);
    if !(1..=MAXIMUM_PAGE_LIMIT).contains(&limit) {
        return Err(format_problem(
            AppError {
                category: REQUEST_INVALID,
                detail: "page limit must be between 1 and 100",
                retry_after_seconds: None,
            },
            request_id,
        ));
    }
    let cursor = query
        .cursor
        .as_deref()
        .map(PageCursor::parse)
        .transpose()
        .map_err(|_| {
            format_problem(
                AppError {
                    category: REQUEST_INVALID,
                    detail: "page cursor is invalid",
                    retry_after_seconds: None,
                },
                request_id,
            )
        })?;
    Ok((limit, cursor))
}

fn ticket_id(value: &str) -> Result<TicketId, TicketValueError> {
    TicketId::parse(value)
}

fn ticket_response(ticket: TicketView, request_id: Uuid) -> Result<TicketResponse, Response> {
    let created_at = format_timestamp(ticket.record.created_at)
        .map_err(|_| ticket_service_problem(TicketServiceError::ClockUnavailable, request_id))?;
    let updated_at = format_timestamp(ticket.effective_updated_at)
        .map_err(|_| ticket_service_problem(TicketServiceError::ClockUnavailable, request_id))?;
    let resolved_at = ticket
        .record
        .resolved_at
        .map(format_timestamp)
        .transpose()
        .map_err(|_| ticket_service_problem(TicketServiceError::ClockUnavailable, request_id))?;
    let closed_at = ticket
        .closed_at
        .map(format_timestamp)
        .transpose()
        .map_err(|_| ticket_service_problem(TicketServiceError::ClockUnavailable, request_id))?;
    Ok(TicketResponse {
        id: ticket.record.id.as_uuid().hyphenated().to_string(),
        owner_id: ticket.record.owner_id.as_uuid().hyphenated().to_string(),
        title: ticket.record.title.as_str().to_owned(),
        description: ticket.record.description.as_str().to_owned(),
        status: ticket.status.as_str(),
        assignee_id: ticket
            .record
            .assignee_id
            .map(|id| id.as_uuid().hyphenated().to_string()),
        created_at,
        updated_at,
        resolved_at,
        closed_at,
    })
}

fn comment_response(comment: CommentRecord, request_id: Uuid) -> Result<CommentResponse, Response> {
    let created_at = format_timestamp(comment.created_at)
        .map_err(|_| ticket_service_problem(TicketServiceError::ClockUnavailable, request_id))?;
    Ok(CommentResponse {
        id: comment.id.hyphenated().to_string(),
        ticket_id: comment.ticket_id.as_uuid().hyphenated().to_string(),
        author_id: comment.author_id.as_uuid().hyphenated().to_string(),
        body: comment.body.as_str().to_owned(),
        created_at,
    })
}

fn ticket_page_response(page: TicketPage, request_id: Uuid) -> Response {
    let items = match page
        .items
        .into_iter()
        .map(|ticket| ticket_response(ticket, request_id))
        .collect::<Result<Vec<_>, _>>()
    {
        Ok(items) => items,
        Err(response) => return response,
    };
    Json(TicketPageResponse {
        items,
        next_cursor: page.next_cursor.map(PageCursor::expose),
    })
    .into_response()
}

fn comment_page_response(page: CommentPage, request_id: Uuid) -> Response {
    let items = match page
        .items
        .into_iter()
        .map(|comment| comment_response(comment, request_id))
        .collect::<Result<Vec<_>, _>>()
    {
        Ok(items) => items,
        Err(response) => return response,
    };
    Json(CommentPageResponse {
        items,
        next_cursor: page.next_cursor.map(PageCursor::expose),
    })
    .into_response()
}

fn ticket_value_problem(error: TicketValueError, request_id: Uuid) -> Response {
    let detail = match error {
        TicketValueError::EmptyText => "text must not be empty",
        TicketValueError::TextTooLong => "text exceeds its character limit",
        TicketValueError::InvalidIdentifier => "identifier is invalid",
        TicketValueError::InvalidCursor => "page cursor is invalid",
    };
    format_problem(
        AppError {
            category: REQUEST_INVALID,
            detail,
            retry_after_seconds: None,
        },
        request_id,
    )
}

fn ticket_service_problem(error: TicketServiceError, request_id: Uuid) -> Response {
    let (category, detail) = match error {
        TicketServiceError::PermissionRequired => (
            PERMISSION_REQUIRED,
            "permission is required for this ticket action",
        ),
        TicketServiceError::NotFound => (NOT_FOUND, "ticket was not found"),
        TicketServiceError::TicketClosed => (TICKET_CLOSED, "ticket is closed"),
        TicketServiceError::TicketNotOpen => (TICKET_NOT_OPEN, "ticket is not open"),
        TicketServiceError::TicketNotInProgress => {
            (TICKET_NOT_IN_PROGRESS, "ticket is not in progress")
        }
        TicketServiceError::TicketNotResolved => (TICKET_NOT_RESOLVED, "ticket is not resolved"),
        TicketServiceError::IdempotencyConflict => (
            IDEMPOTENCY_CONFLICT,
            "idempotency key conflicts with an earlier request",
        ),
        TicketServiceError::StorageUnavailable => {
            (STORAGE_UNAVAILABLE, "ticket storage is unavailable")
        }
        TicketServiceError::StoredDataInvalid | TicketServiceError::ClockUnavailable => {
            (super::INTERNAL_ERROR, "internal server error")
        }
    };
    format_problem(
        AppError {
            category,
            detail,
            retry_after_seconds: None,
        },
        request_id,
    )
}
