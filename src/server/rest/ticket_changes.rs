use axum::Json;
use axum::Router;
use axum::extract::rejection::PathRejection;
use axum::extract::{Path, State};
use axum::routing::post;
use time::OffsetDateTime;
use time::format_description::well_known::Rfc3339;
use tracing::error;

use crate::services::accounts::actor::Actor;
use crate::services::tickets::lifecycle::TransitionRefusal;
use crate::services::tickets::service::ChangeTicketError;
use crate::services::tickets::ticket::TicketStatus;

use super::RestState;
use super::authentication::CurrentActor;
use super::json_body::invalid_fields;
use super::problem::{
    AppError, INTERNAL_ERROR, NOT_FOUND, PERMISSION_REQUIRED, REOPEN_WINDOW_ENDED, TICKET_CLOSED,
    TICKET_TRANSITION_REFUSED,
};
use super::tickets::{
    TICKET_NOT_FOUND_DETAIL, TicketBody, invalid_path_id, parse_ticket_id, response_format_failed,
};

const RACED_DETAIL: &str = "the ticket changed while this request ran; read it again";

pub fn ticket_change_routes() -> Router<RestState> {
    Router::new()
        .route("/tickets/{id}/take", post(take_ticket))
        .route("/tickets/{id}/resolve", post(resolve_ticket))
        .route("/tickets/{id}/reopen", post(reopen_ticket))
}

struct ChangeWording {
    only_from: &'static str,
    permission: &'static str,
}

const TAKE_WORDING: ChangeWording = ChangeWording {
    only_from: "only an open ticket can be taken",
    permission: "Only an agent can take a ticket.",
};

const RESOLVE_WORDING: ChangeWording = ChangeWording {
    only_from: "only an in_progress ticket can be resolved",
    permission: "Only an agent can resolve a ticket.",
};

const REOPEN_WORDING: ChangeWording = ChangeWording {
    only_from: "only a resolved ticket can be reopened",
    permission: "Only the customer who opened a ticket can reopen it.",
};

#[derive(Clone, Copy)]
enum ChangeKind {
    Take,
    Resolve,
    Reopen,
}

async fn take_ticket(
    State(state): State<RestState>,
    CurrentActor(actor): CurrentActor,
    path: Result<Path<String>, PathRejection>,
) -> Result<Json<TicketBody>, AppError> {
    change_ticket(state, actor, path, ChangeKind::Take, TAKE_WORDING).await
}

async fn resolve_ticket(
    State(state): State<RestState>,
    CurrentActor(actor): CurrentActor,
    path: Result<Path<String>, PathRejection>,
) -> Result<Json<TicketBody>, AppError> {
    change_ticket(state, actor, path, ChangeKind::Resolve, RESOLVE_WORDING).await
}

async fn reopen_ticket(
    State(state): State<RestState>,
    CurrentActor(actor): CurrentActor,
    path: Result<Path<String>, PathRejection>,
) -> Result<Json<TicketBody>, AppError> {
    change_ticket(state, actor, path, ChangeKind::Reopen, REOPEN_WORDING).await
}

async fn change_ticket(
    state: RestState,
    actor: Actor,
    path: Result<Path<String>, PathRejection>,
    kind: ChangeKind,
    wording: ChangeWording,
) -> Result<Json<TicketBody>, AppError> {
    let Path(raw_id) = path.map_err(|_| invalid_path_id())?;
    let id = parse_ticket_id(&raw_id).map_err(|field| invalid_fields(vec![field]))?;
    let outcome = match kind {
        ChangeKind::Take => state.tickets.take_ticket(&actor, id).await,
        ChangeKind::Resolve => state.tickets.resolve_ticket(&actor, id).await,
        ChangeKind::Reopen => state.tickets.reopen_ticket(&actor, id).await,
    };
    let ticket = outcome.map_err(|failure| change_problem(failure, wording))?;
    let body = TicketBody::try_from(&ticket).map_err(response_format_failed)?;
    Ok(Json(body))
}

fn change_problem(failure: ChangeTicketError, wording: ChangeWording) -> AppError {
    match failure {
        ChangeTicketError::NotFound => AppError::new(NOT_FOUND, TICKET_NOT_FOUND_DETAIL),
        ChangeTicketError::Refused(TransitionRefusal::PermissionRequired) => {
            AppError::new(PERMISSION_REQUIRED, wording.permission)
        }
        ChangeTicketError::Refused(TransitionRefusal::Closed { closed_at }) => {
            ticket_closed_problem(closed_at)
        }
        ChangeTicketError::Refused(TransitionRefusal::NotYetDue) => {
            error!("a ticket change reached the route before its close was due");
            INTERNAL_ERROR.error()
        }
        ChangeTicketError::Refused(TransitionRefusal::WrongStatus { current }) => {
            wrong_status_problem(current, wording.only_from)
        }
        ChangeTicketError::Refused(TransitionRefusal::WindowEnded { ended_at }) => {
            window_ended_problem(ended_at)
        }
        ChangeTicketError::Raced => AppError::new(TICKET_TRANSITION_REFUSED, RACED_DETAIL),
        ChangeTicketError::Unavailable(cause) => {
            error!(%cause, "changing a ticket failed");
            INTERNAL_ERROR.error()
        }
    }
}

pub(super) fn ticket_closed_problem(closed_at: Option<OffsetDateTime>) -> AppError {
    let Some(closed_at) = closed_at else {
        return TICKET_CLOSED.error();
    };
    match closed_at.format(&Rfc3339) {
        Ok(closed_text) => AppError::new(
            TICKET_CLOSED,
            format!("this ticket closed at {closed_text}; nothing on it changes"),
        ),
        Err(cause) => response_format_failed(cause),
    }
}

fn window_ended_problem(ended_at: OffsetDateTime) -> AppError {
    match ended_at.format(&Rfc3339) {
        Ok(ended_text) => AppError::new(
            REOPEN_WINDOW_ENDED,
            format!("the reopen window ended at {ended_text}"),
        ),
        Err(cause) => response_format_failed(cause),
    }
}

fn wrong_status_problem(current: TicketStatus, only_from: &str) -> AppError {
    AppError::new(
        TICKET_TRANSITION_REFUSED,
        format!("ticket is {}; {only_from}", current.as_str()),
    )
}
