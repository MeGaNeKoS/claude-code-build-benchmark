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

impl From<Uuid> for TicketId {
    fn from(id: Uuid) -> Self {
        Self(id)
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

    pub fn parse(raw: &str) -> Option<TicketStatus> {
        match raw {
            "open" => Some(Self::Open),
            "in_progress" => Some(Self::InProgress),
            "resolved" => Some(Self::Resolved),
            "closed" => Some(Self::Closed),
            _ => None,
        }
    }
}

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum TicketScope {
    OpenedBy(AccountId),
    All,
}

pub struct NewTicket {
    pub id: TicketId,
    pub opened_by: AccountId,
    pub title: Title,
    pub description: Description,
    pub now: OffsetDateTime,
}

#[derive(Clone, Debug)]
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

pub struct StoredTicket {
    pub id: TicketId,
    pub opened_by: AccountId,
    pub assigned_to: Option<AccountId>,
    pub title: Title,
    pub description: Description,
    pub status: TicketStatus,
    pub created_at: OffsetDateTime,
    pub updated_at: OffsetDateTime,
    pub resolved_at: Option<OffsetDateTime>,
    pub closed_at: Option<OffsetDateTime>,
}

impl Ticket {
    pub fn from_stored(stored: StoredTicket) -> Ticket {
        Ticket {
            id: stored.id,
            opened_by: stored.opened_by,
            assigned_to: stored.assigned_to,
            title: stored.title,
            description: stored.description,
            status: stored.status,
            created_at: stored.created_at,
            updated_at: stored.updated_at,
            resolved_at: stored.resolved_at,
            closed_at: stored.closed_at,
        }
    }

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

    pub(super) fn taken_by(self, agent: AccountId, now: OffsetDateTime) -> Ticket {
        Ticket {
            status: TicketStatus::InProgress,
            assigned_to: Some(agent),
            updated_at: now,
            ..self
        }
    }

    pub(super) fn resolved_at_time(self, now: OffsetDateTime) -> Ticket {
        Ticket {
            status: TicketStatus::Resolved,
            resolved_at: Some(now),
            updated_at: now,
            ..self
        }
    }

    pub(super) fn closed_at_time(self, closed_at: OffsetDateTime, now: OffsetDateTime) -> Ticket {
        Ticket {
            status: TicketStatus::Closed,
            closed_at: Some(closed_at),
            updated_at: now,
            ..self
        }
    }

    pub(super) fn reopened(self, now: OffsetDateTime) -> Ticket {
        Ticket {
            status: TicketStatus::Open,
            assigned_to: None,
            resolved_at: None,
            updated_at: now,
            ..self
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
