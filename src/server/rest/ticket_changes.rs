use axum::Json;
use axum::Router;
use axum::extract::rejection::PathRejection;
use axum::extract::{Path, State};
use axum::routing::post;
use tracing::error;

use crate::services::tickets::lifecycle::TransitionRefusal;
use crate::services::tickets::service::ChangeTicketError;
use crate::services::tickets::ticket::TicketStatus;

use super::RestState;
use super::authentication::CurrentActor;
use super::json_body::invalid_fields;
use super::problem::{
    AppError, INTERNAL_ERROR, NOT_FOUND, PERMISSION_REQUIRED, TICKET_CLOSED,
    TICKET_TRANSITION_REFUSED,
};
use super::tickets::{
    TICKET_NOT_FOUND_DETAIL, TicketBody, invalid_path_id, parse_ticket_id, response_format_failed,
};

const RACED_DETAIL: &str = "the ticket changed while this request ran; read it again";

pub fn ticket_change_routes() -> Router<RestState> {
    Router::new().route("/tickets/{id}/take", post(take_ticket))
}

struct ChangeWording {
    only_from: &'static str,
    permission: &'static str,
}

const TAKE_WORDING: ChangeWording = ChangeWording {
    only_from: "only an open ticket can be taken",
    permission: "Only an agent can take a ticket.",
};

async fn take_ticket(
    State(state): State<RestState>,
    CurrentActor(actor): CurrentActor,
    path: Result<Path<String>, PathRejection>,
) -> Result<Json<TicketBody>, AppError> {
    let Path(raw_id) = path.map_err(|_| invalid_path_id())?;
    let id = parse_ticket_id(&raw_id).map_err(|field| invalid_fields(vec![field]))?;
    let ticket = state
        .tickets
        .take_ticket(&actor, id)
        .await
        .map_err(|failure| change_problem(failure, TAKE_WORDING))?;
    let body = TicketBody::try_from(&ticket).map_err(response_format_failed)?;
    Ok(Json(body))
}

fn change_problem(failure: ChangeTicketError, wording: ChangeWording) -> AppError {
    match failure {
        ChangeTicketError::NotFound => AppError::new(NOT_FOUND, TICKET_NOT_FOUND_DETAIL),
        ChangeTicketError::Refused(TransitionRefusal::PermissionRequired) => {
            AppError::new(PERMISSION_REQUIRED, wording.permission)
        }
        ChangeTicketError::Refused(TransitionRefusal::Closed) => TICKET_CLOSED.error(),
        ChangeTicketError::Refused(TransitionRefusal::WrongStatus { current }) => {
            wrong_status_problem(current, wording.only_from)
        }
        ChangeTicketError::Raced => AppError::new(TICKET_TRANSITION_REFUSED, RACED_DETAIL),
        ChangeTicketError::Unavailable(cause) => {
            error!(%cause, "changing a ticket failed");
            INTERNAL_ERROR.error()
        }
    }
}

fn wrong_status_problem(current: TicketStatus, only_from: &str) -> AppError {
    AppError::new(
        TICKET_TRANSITION_REFUSED,
        format!("ticket is {}; {only_from}", current.as_str()),
    )
}
