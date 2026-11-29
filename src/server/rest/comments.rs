use axum::Json;
use axum::Router;
use axum::extract::rejection::{JsonRejection, PathRejection, QueryRejection};
use axum::extract::{Path, Query, State};
use axum::http::StatusCode;
use axum::routing::post;
use serde::{Deserialize, Serialize};
use time::format_description::well_known::Rfc3339;
use tracing::error;

use crate::services::tickets::comment::{Comment, CommentBody, CommentId};
use crate::services::tickets::page::Page;
use crate::services::tickets::service::CommentError;

use super::RestState;
use super::authentication::CurrentActor;
use super::json_body::{field_error, invalid_fields, rejected_body};
use super::paging::{
    INVALID_CURSOR_RULE, ListQuery, encode_cursor, parse_list_query, query_unreadable,
};
use super::problem::{AppError, INTERNAL_ERROR, NOT_FOUND};
use super::ticket_changes::ticket_closed_problem;
use super::tickets::{
    TICKET_NOT_FOUND_DETAIL, invalid_path_id, parse_ticket_id, response_format_failed,
};

pub fn comment_routes() -> Router<RestState> {
    Router::new().route(
        "/tickets/{id}/comments",
        post(add_comment).get(list_comments),
    )
}

#[derive(Deserialize)]
struct AddCommentBody {
    body: String,
}

#[derive(Serialize)]
struct CommentResponse {
    id: String,
    ticket_id: String,
    author_id: String,
    author_role: &'static str,
    body: String,
    created_at: String,
}

#[derive(Serialize)]
struct CommentPageBody {
    items: Vec<CommentResponse>,
    next_cursor: Option<String>,
}

impl TryFrom<&Comment> for CommentResponse {
    type Error = time::error::Format;

    fn try_from(comment: &Comment) -> Result<Self, Self::Error> {
        Ok(Self {
            id: comment.id().as_uuid().to_string(),
            ticket_id: comment.ticket_id().as_uuid().to_string(),
            author_id: comment.author_id().as_uuid().to_string(),
            author_role: comment.author_role().as_str(),
            body: comment.body().as_str().to_owned(),
            created_at: comment.created_at().format(&Rfc3339)?,
        })
    }
}

impl TryFrom<&Page<Comment, CommentId>> for CommentPageBody {
    type Error = time::error::Format;

    fn try_from(page: &Page<Comment, CommentId>) -> Result<Self, Self::Error> {
        let items = page
            .items
            .iter()
            .map(CommentResponse::try_from)
            .collect::<Result<Vec<_>, _>>()?;
        Ok(Self {
            items,
            next_cursor: page.next_after.map(|id| encode_cursor(id.as_uuid())),
        })
    }
}

async fn add_comment(
    State(state): State<RestState>,
    CurrentActor(actor): CurrentActor,
    path: Result<Path<String>, PathRejection>,
    body: Result<Json<AddCommentBody>, JsonRejection>,
) -> Result<(StatusCode, Json<CommentResponse>), AppError> {
    let Path(raw_id) = path.map_err(|_| invalid_path_id())?;
    let ticket_id = parse_ticket_id(&raw_id).map_err(|field| invalid_fields(vec![field]))?;
    let Json(body) = body.map_err(rejected_body)?;
    let comment_body = CommentBody::parse(&body.body)
        .map_err(|rule| invalid_fields(vec![field_error("body", rule)]))?;
    let comment = state
        .tickets
        .add_comment(&actor, ticket_id, comment_body)
        .await
        .map_err(comment_problem)?;
    let body = CommentResponse::try_from(&comment).map_err(response_format_failed)?;
    Ok((StatusCode::CREATED, Json(body)))
}

async fn list_comments(
    State(state): State<RestState>,
    CurrentActor(actor): CurrentActor,
    path: Result<Path<String>, PathRejection>,
    query: Result<Query<ListQuery>, QueryRejection>,
) -> Result<Json<CommentPageBody>, AppError> {
    let Path(raw_id) = path.map_err(|_| invalid_path_id())?;
    let ticket_id = parse_ticket_id(&raw_id).map_err(|field| invalid_fields(vec![field]))?;
    let Query(query) = query.map_err(query_unreadable)?;
    let (page_size, after) = parse_list_query(query).map_err(invalid_fields)?;
    let page = state
        .tickets
        .list_comments(&actor, ticket_id, after.map(CommentId::from), page_size)
        .await
        .map_err(comment_problem)?;
    let body = CommentPageBody::try_from(&page).map_err(response_format_failed)?;
    Ok(Json(body))
}

fn comment_problem(failure: CommentError) -> AppError {
    match failure {
        CommentError::NotFound => AppError::new(NOT_FOUND, TICKET_NOT_FOUND_DETAIL),
        CommentError::CursorUnknown => {
            invalid_fields(vec![field_error("cursor", INVALID_CURSOR_RULE)])
        }
        CommentError::TicketClosed { closed_at } => ticket_closed_problem(closed_at),
        CommentError::Unavailable(cause) => {
            error!(%cause, "handling ticket comments failed");
            INTERNAL_ERROR.error()
        }
    }
}
