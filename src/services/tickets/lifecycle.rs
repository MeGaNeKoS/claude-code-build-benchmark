use time::{Duration, OffsetDateTime};

use super::ticket::{Ticket, TicketStatus};

pub const TICKET_WINDOW: Duration = Duration::days(7);

pub fn accepts_writes(ticket: &Ticket, now: OffsetDateTime) -> bool {
    match ticket.status() {
        TicketStatus::Open | TicketStatus::InProgress => true,
        TicketStatus::Closed => false,
        TicketStatus::Resolved => ticket
            .resolved_at()
            .is_some_and(|resolved_at| now < resolved_at + TICKET_WINDOW),
    }
}
