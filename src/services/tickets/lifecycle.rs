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
    Close,
}

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum TransitionRefusal {
    PermissionRequired,
    Closed { closed_at: Option<OffsetDateTime> },
    WrongStatus { current: TicketStatus },
    WindowEnded { ended_at: OffsetDateTime },
    NotYetDue,
}

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum WriteState {
    Accepting,
    Closed { closed_at: Option<OffsetDateTime> },
}

pub fn write_state(ticket: &Ticket, now: OffsetDateTime) -> WriteState {
    match ticket.status() {
        TicketStatus::Open | TicketStatus::InProgress => WriteState::Accepting,
        TicketStatus::Closed => WriteState::Closed {
            closed_at: closed_at_of(ticket),
        },
        TicketStatus::Resolved => match window_end(ticket) {
            None => WriteState::Closed { closed_at: None },
            Some(ended_at) if now >= ended_at => WriteState::Closed {
                closed_at: Some(ended_at),
            },
            Some(_) => WriteState::Accepting,
        },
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
        TicketChange::Close => close(ticket, now),
    }
}

fn take(ticket: &Ticket, by: Actor, now: OffsetDateTime) -> Result<Ticket, TransitionRefusal> {
    if by.role != Role::Agent {
        return Err(TransitionRefusal::PermissionRequired);
    }
    refuse_if_closed(ticket, now)?;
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
    refuse_if_closed(ticket, now)?;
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

fn close(ticket: &Ticket, now: OffsetDateTime) -> Result<Ticket, TransitionRefusal> {
    if ticket.status() != TicketStatus::Resolved {
        return Err(TransitionRefusal::WrongStatus {
            current: ticket.status(),
        });
    }
    let Some(ended_at) = window_end(ticket) else {
        return Err(TransitionRefusal::Closed { closed_at: None });
    };
    if now < ended_at {
        return Err(TransitionRefusal::NotYetDue);
    }
    Ok(ticket.clone().closed_at_time(ended_at, now))
}

fn refuse_if_closed(ticket: &Ticket, now: OffsetDateTime) -> Result<(), TransitionRefusal> {
    match write_state(ticket, now) {
        WriteState::Accepting => Ok(()),
        WriteState::Closed { closed_at } => Err(TransitionRefusal::Closed { closed_at }),
    }
}

fn closed_refusal(ticket: &Ticket) -> TransitionRefusal {
    match closed_at_of(ticket) {
        Some(ended_at) => TransitionRefusal::WindowEnded { ended_at },
        None => TransitionRefusal::Closed { closed_at: None },
    }
}

fn reopen_resolved(ticket: &Ticket, now: OffsetDateTime) -> Result<Ticket, TransitionRefusal> {
    let Some(ended_at) = window_end(ticket) else {
        return Err(TransitionRefusal::Closed { closed_at: None });
    };
    if now >= ended_at {
        return Err(TransitionRefusal::WindowEnded { ended_at });
    }
    Ok(ticket.clone().reopened(now))
}

fn closed_at_of(ticket: &Ticket) -> Option<OffsetDateTime> {
    ticket.closed_at().or_else(|| window_end(ticket))
}

fn window_end(ticket: &Ticket) -> Option<OffsetDateTime> {
    ticket
        .resolved_at()
        .map(|resolved_at| resolved_at + TICKET_WINDOW)
}
