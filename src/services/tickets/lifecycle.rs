use time::{Duration, OffsetDateTime};

use crate::services::accounts::account::Role;
use crate::services::accounts::actor::Actor;

use super::ticket::{Ticket, TicketStatus};

pub const TICKET_WINDOW: Duration = Duration::days(7);

#[derive(Clone, Copy, Debug)]
pub enum TicketChange {
    Take { by: Actor },
    Resolve { by: Actor },
    Reopen { by: Actor },
}

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum TransitionRefusal {
    PermissionRequired,
    Closed,
    WrongStatus { current: TicketStatus },
    WindowEnded { ended_at: OffsetDateTime },
}

pub fn accepts_writes(ticket: &Ticket, now: OffsetDateTime) -> bool {
    match ticket.status() {
        TicketStatus::Open | TicketStatus::InProgress => true,
        TicketStatus::Closed => false,
        TicketStatus::Resolved => ticket
            .resolved_at()
            .is_some_and(|resolved_at| now < resolved_at + TICKET_WINDOW),
    }
}

pub fn transition(
    ticket: &Ticket,
    change: TicketChange,
    now: OffsetDateTime,
) -> Result<Ticket, TransitionRefusal> {
    match change {
        TicketChange::Take { by } => take(ticket, by, now),
        TicketChange::Resolve { by } => resolve(ticket, by, now),
        TicketChange::Reopen { by } => reopen(ticket, by, now),
    }
}

fn take(ticket: &Ticket, by: Actor, now: OffsetDateTime) -> Result<Ticket, TransitionRefusal> {
    if by.role != Role::Agent {
        return Err(TransitionRefusal::PermissionRequired);
    }
    if !accepts_writes(ticket, now) {
        return Err(TransitionRefusal::Closed);
    }
    if ticket.status() != TicketStatus::Open {
        return Err(TransitionRefusal::WrongStatus {
            current: ticket.status(),
        });
    }
    Ok(ticket.clone().taken_by(by.account_id, now))
}

fn resolve(ticket: &Ticket, by: Actor, now: OffsetDateTime) -> Result<Ticket, TransitionRefusal> {
    if by.role != Role::Agent {
        return Err(TransitionRefusal::PermissionRequired);
    }
    if !accepts_writes(ticket, now) {
        return Err(TransitionRefusal::Closed);
    }
    if ticket.status() != TicketStatus::InProgress {
        return Err(TransitionRefusal::WrongStatus {
            current: ticket.status(),
        });
    }
    Ok(ticket.clone().resolved_at_time(now))
}

fn reopen(ticket: &Ticket, by: Actor, now: OffsetDateTime) -> Result<Ticket, TransitionRefusal> {
    if by.role != Role::Customer {
        return Err(TransitionRefusal::PermissionRequired);
    }
    match ticket.status() {
        TicketStatus::Open | TicketStatus::InProgress => Err(TransitionRefusal::WrongStatus {
            current: ticket.status(),
        }),
        TicketStatus::Closed => Err(closed_refusal(ticket)),
        TicketStatus::Resolved => reopen_resolved(ticket, now),
    }
}

fn closed_refusal(ticket: &Ticket) -> TransitionRefusal {
    match ticket.closed_at().or_else(|| window_end(ticket)) {
        Some(ended_at) => TransitionRefusal::WindowEnded { ended_at },
        None => TransitionRefusal::Closed,
    }
}

fn reopen_resolved(ticket: &Ticket, now: OffsetDateTime) -> Result<Ticket, TransitionRefusal> {
    let Some(ended_at) = window_end(ticket) else {
        return Err(TransitionRefusal::Closed);
    };
    if now >= ended_at {
        return Err(TransitionRefusal::WindowEnded { ended_at });
    }
    Ok(ticket.clone().reopened(now))
}

fn window_end(ticket: &Ticket) -> Option<OffsetDateTime> {
    ticket
        .resolved_at()
        .map(|resolved_at| resolved_at + TICKET_WINDOW)
}
