use axum::Json;
use axum::Router;
use axum::extract::State;
use axum::extract::rejection::JsonRejection;
use axum::http::StatusCode;
use axum::routing::post;
use serde::{Deserialize, Serialize};
use time::format_description::well_known::Rfc3339;
use tracing::error;

use crate::services::tickets::description::Description;
use crate::services::tickets::service::OpenTicketError;
use crate::services::tickets::ticket::Ticket;
use crate::services::tickets::title::Title;

use super::RestState;
use super::authentication::CurrentActor;
use super::json_body::{field_error, invalid_fields, rejected_body};
use super::problem::{AppError, INTERNAL_ERROR, PERMISSION_REQUIRED, ProblemFieldError};

pub fn ticket_routes() -> Router<RestState> {
    Router::new().route("/tickets", post(open_ticket))
}

#[derive(Deserialize)]
struct OpenTicketBody {
    title: String,
    description: String,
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

fn open_ticket_problem(failure: OpenTicketError) -> AppError {
    match failure {
        OpenTicketError::AgentsDoNotOpenTickets => PERMISSION_REQUIRED.error(),
        OpenTicketError::Unavailable(cause) => {
            error!(%cause, "opening a ticket failed");
            INTERNAL_ERROR.error()
        }
    }
}

fn response_format_failed(cause: time::error::Format) -> AppError {
    error!(%cause, "formatting the opened ticket failed");
    INTERNAL_ERROR.error()
}
