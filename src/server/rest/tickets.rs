use axum::Json;
use axum::Router;
use axum::extract::rejection::{JsonRejection, PathRejection, QueryRejection};
use axum::extract::{Path, Query, State};
use axum::http::StatusCode;
use axum::routing::{get, post};
use serde::{Deserialize, Serialize};
use time::format_description::well_known::Rfc3339;
use tracing::error;
use uuid::Uuid;

use crate::services::tickets::description::Description;
use crate::services::tickets::page::{Page, PageSize, PageSizeError};
use crate::services::tickets::service::{OpenTicketError, SeeTicketError};
use crate::services::tickets::ticket::{Ticket, TicketId};
use crate::services::tickets::title::Title;

use super::RestState;
use super::authentication::CurrentActor;
use super::cursor::{decode_ticket_cursor, encode_ticket_cursor};
use super::json_body::{field_error, invalid_fields, rejected_body};
use super::problem::{AppError, INTERNAL_ERROR, NOT_FOUND, PERMISSION_REQUIRED, ProblemFieldError};

const TICKET_NOT_FOUND_DETAIL: &str = "No ticket with this id is visible to you.";
const INVALID_ID_RULE: &str = "id must be a ticket id";
const INVALID_CURSOR_RULE: &str = "cursor must be a cursor from a previous page";
const QUERY_UNREADABLE_RULE: &str = "the query string could not be read";

pub fn ticket_routes() -> Router<RestState> {
    Router::new()
        .route("/tickets", post(open_ticket).get(list_tickets))
        .route("/tickets/{id}", get(get_ticket))
}

#[derive(Deserialize)]
struct OpenTicketBody {
    title: String,
    description: String,
}

#[derive(Deserialize)]
struct ListQuery {
    limit: Option<String>,
    cursor: Option<String>,
}

#[derive(Serialize)]
pub struct TicketBody {
    id: String,
    title: String,
    description: String,
    status: &'static str,
    opened_by: String,
    assigned_to: Option<String>,
    created_at: String,
    updated_at: String,
    resolved_at: Option<String>,
    closed_at: Option<String>,
}

#[derive(Serialize)]
struct TicketPageBody {
    items: Vec<TicketBody>,
    next_cursor: Option<String>,
}

impl TryFrom<&Ticket> for TicketBody {
    type Error = time::error::Format;

    fn try_from(ticket: &Ticket) -> Result<Self, Self::Error> {
        Ok(Self {
            id: ticket.id().as_uuid().to_string(),
            title: ticket.title().as_str().to_owned(),
            description: ticket.description().as_str().to_owned(),
            status: ticket.status().as_str(),
            opened_by: ticket.opened_by().as_uuid().to_string(),
            assigned_to: ticket.assigned_to().map(|id| id.as_uuid().to_string()),
            created_at: ticket.created_at().format(&Rfc3339)?,
            updated_at: ticket.updated_at().format(&Rfc3339)?,
            resolved_at: ticket
                .resolved_at()
                .map(|time| time.format(&Rfc3339))
                .transpose()?,
            closed_at: ticket
                .closed_at()
                .map(|time| time.format(&Rfc3339))
                .transpose()?,
        })
    }
}

impl TryFrom<&Page<Ticket>> for TicketPageBody {
    type Error = time::error::Format;

    fn try_from(page: &Page<Ticket>) -> Result<Self, Self::Error> {
        let items = page
            .items
            .iter()
            .map(TicketBody::try_from)
            .collect::<Result<Vec<_>, _>>()?;
        Ok(Self {
            items,
            next_cursor: page.next_after.map(encode_ticket_cursor),
        })
    }
}

async fn open_ticket(
    State(state): State<RestState>,
    CurrentActor(actor): CurrentActor,
    body: Result<Json<OpenTicketBody>, JsonRejection>,
) -> Result<(StatusCode, Json<TicketBody>), AppError> {
    let Json(body) = body.map_err(rejected_body)?;
    let (title, description) = parse_ticket_fields(body).map_err(invalid_fields)?;
    let ticket = state
        .tickets
        .open_ticket(&actor, title, description)
        .await
        .map_err(open_ticket_problem)?;
    let body = TicketBody::try_from(&ticket).map_err(response_format_failed)?;
    Ok((StatusCode::CREATED, Json(body)))
}

async fn list_tickets(
    State(state): State<RestState>,
    CurrentActor(actor): CurrentActor,
    query: Result<Query<ListQuery>, QueryRejection>,
) -> Result<Json<TicketPageBody>, AppError> {
    let Query(query) = query.map_err(query_unreadable)?;
    let (page_size, after) = parse_list_query(query).map_err(invalid_fields)?;
    let page = state
        .tickets
        .list_tickets(&actor, after, page_size)
        .await
        .map_err(see_ticket_problem)?;
    let body = TicketPageBody::try_from(&page).map_err(response_format_failed)?;
    Ok(Json(body))
}

async fn get_ticket(
    State(state): State<RestState>,
    CurrentActor(actor): CurrentActor,
    path: Result<Path<String>, PathRejection>,
) -> Result<Json<TicketBody>, AppError> {
    let Path(raw_id) = path.map_err(|_| invalid_path_id())?;
    let id = parse_ticket_id(&raw_id).map_err(|field| invalid_fields(vec![field]))?;
    let ticket = state
        .tickets
        .ticket_for(&actor, id)
        .await
        .map_err(see_ticket_problem)?;
    let body = TicketBody::try_from(&ticket).map_err(response_format_failed)?;
    Ok(Json(body))
}

fn parse_ticket_fields(
    body: OpenTicketBody,
) -> Result<(Title, Description), Vec<ProblemFieldError>> {
    let title = Title::parse(&body.title).map_err(|rule| field_error("title", rule));
    let description =
        Description::parse(&body.description).map_err(|rule| field_error("description", rule));
    match (title, description) {
        (Ok(title), Ok(description)) => Ok((title, description)),
        (title, description) => {
            let field_errors = [title.err(), description.err()]
                .into_iter()
                .flatten()
                .collect();
            Err(field_errors)
        }
    }
}

fn parse_list_query(
    query: ListQuery,
) -> Result<(PageSize, Option<TicketId>), Vec<ProblemFieldError>> {
    let page_size = parse_limit(query.limit.as_deref());
    let after = parse_cursor(query.cursor.as_deref());
    match (page_size, after) {
        (Ok(page_size), Ok(after)) => Ok((page_size, after)),
        (page_size, after) => {
            let field_errors = [page_size.err(), after.err()]
                .into_iter()
                .flatten()
                .collect();
            Err(field_errors)
        }
    }
}

fn parse_limit(raw: Option<&str>) -> Result<PageSize, ProblemFieldError> {
    let count = raw
        .map(str::parse::<u32>)
        .transpose()
        .map_err(|_| field_error("limit", PageSizeError))?;
    PageSize::parse(count).map_err(|rule| field_error("limit", rule))
}

fn parse_cursor(raw: Option<&str>) -> Result<Option<TicketId>, ProblemFieldError> {
    raw.map(|raw| {
        decode_ticket_cursor(raw).ok_or_else(|| field_error("cursor", INVALID_CURSOR_RULE))
    })
    .transpose()
}

fn parse_ticket_id(raw: &str) -> Result<TicketId, ProblemFieldError> {
    Uuid::parse_str(raw)
        .map(TicketId::from)
        .map_err(|_| field_error("id", INVALID_ID_RULE))
}

fn invalid_path_id() -> AppError {
    invalid_fields(vec![field_error("id", INVALID_ID_RULE)])
}

fn query_unreadable(_rejection: QueryRejection) -> AppError {
    invalid_fields(vec![field_error("limit", QUERY_UNREADABLE_RULE)])
}

fn open_ticket_problem(failure: OpenTicketError) -> AppError {
    match failure {
        OpenTicketError::AgentsDoNotOpenTickets => PERMISSION_REQUIRED.error(),
        OpenTicketError::Unavailable(cause) => {
            error!(%cause, "opening a ticket failed");
            INTERNAL_ERROR.error()
        }
    }
}

fn see_ticket_problem(failure: SeeTicketError) -> AppError {
    match failure {
        SeeTicketError::NotFound => AppError::new(NOT_FOUND, TICKET_NOT_FOUND_DETAIL),
        SeeTicketError::CursorUnknown => {
            invalid_fields(vec![field_error("cursor", INVALID_CURSOR_RULE)])
        }
        SeeTicketError::Unavailable(cause) => {
            error!(%cause, "reading tickets failed");
            INTERNAL_ERROR.error()
        }
    }
}

fn response_format_failed(cause: time::error::Format) -> AppError {
    error!(%cause, "formatting the ticket response failed");
    INTERNAL_ERROR.error()
}
