use time::OffsetDateTime;
use uuid::Uuid;

use crate::services::accounts::account::AccountId;

use super::description::Description;
use super::title::Title;

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct TicketId(Uuid);

impl TicketId {
    pub fn new_v7() -> Self {
        Self(Uuid::now_v7())
    }

    pub fn as_uuid(&self) -> Uuid {
        self.0
    }
}

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum TicketStatus {
    Open,
    InProgress,
    Resolved,
    Closed,
}

impl TicketStatus {
    pub fn as_str(self) -> &'static str {
        match self {
            Self::Open => "open",
            Self::InProgress => "in_progress",
            Self::Resolved => "resolved",
            Self::Closed => "closed",
        }
    }
}

pub struct NewTicket {
    pub id: TicketId,
    pub opened_by: AccountId,
    pub title: Title,
    pub description: Description,
    pub now: OffsetDateTime,
}

#[derive(Debug)]
pub struct Ticket {
    id: TicketId,
    opened_by: AccountId,
    assigned_to: Option<AccountId>,
    title: Title,
    description: Description,
    status: TicketStatus,
    created_at: OffsetDateTime,
    updated_at: OffsetDateTime,
    resolved_at: Option<OffsetDateTime>,
    closed_at: Option<OffsetDateTime>,
}

impl Ticket {
    pub fn open(ticket: NewTicket) -> Ticket {
        Ticket {
            id: ticket.id,
            opened_by: ticket.opened_by,
            assigned_to: None,
            title: ticket.title,
            description: ticket.description,
            status: TicketStatus::Open,
            created_at: ticket.now,
            updated_at: ticket.now,
            resolved_at: None,
            closed_at: None,
        }
    }

    pub fn id(&self) -> TicketId {
        self.id
    }

    pub fn opened_by(&self) -> AccountId {
        self.opened_by
    }

    pub fn assigned_to(&self) -> Option<AccountId> {
        self.assigned_to
    }

    pub fn title(&self) -> &Title {
        &self.title
    }

    pub fn description(&self) -> &Description {
        &self.description
    }

    pub fn status(&self) -> TicketStatus {
        self.status
    }

    pub fn created_at(&self) -> OffsetDateTime {
        self.created_at
    }

    pub fn updated_at(&self) -> OffsetDateTime {
        self.updated_at
    }

    pub fn resolved_at(&self) -> Option<OffsetDateTime> {
        self.resolved_at
    }

    pub fn closed_at(&self) -> Option<OffsetDateTime> {
        self.closed_at
    }
}
