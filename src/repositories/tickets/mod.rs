use std::error::Error;

use sqlx::SqlitePool;
use time::OffsetDateTime;
use time::format_description::well_known::Rfc3339;

use crate::services::accounts::store::StoreFuture;
use crate::services::tickets::store::{TicketStore, TicketStoreError};
use crate::services::tickets::ticket::Ticket;

const INSERT_TICKET_SQL: &str = "INSERT INTO tickets \
     (id, opened_by, assigned_to, title, description, status, created_at, updated_at, resolved_at, closed_at) \
     VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)";

pub struct SqliteTicketStore {
    pool: SqlitePool,
}

impl SqliteTicketStore {
    pub fn new(pool: SqlitePool) -> Self {
        Self { pool }
    }
}

impl TicketStore for SqliteTicketStore {
    fn insert_ticket(&self, ticket: &Ticket) -> StoreFuture<'_, Result<(), TicketStoreError>> {
        let row = TicketRow::from_ticket(ticket);
        Box::pin(async move {
            let row = row.map_err(unavailable)?;
            sqlx::query(INSERT_TICKET_SQL)
                .bind(row.id)
                .bind(row.opened_by)
                .bind(row.assigned_to)
                .bind(row.title)
                .bind(row.description)
                .bind(row.status)
                .bind(row.created_at)
                .bind(row.updated_at)
                .bind(row.resolved_at)
                .bind(row.closed_at)
                .execute(&self.pool)
                .await
                .map_err(unavailable)?;
            Ok(())
        })
    }
}

struct TicketRow {
    id: String,
    opened_by: String,
    assigned_to: Option<String>,
    title: String,
    description: String,
    status: &'static str,
    created_at: String,
    updated_at: String,
    resolved_at: Option<String>,
    closed_at: Option<String>,
}

impl TicketRow {
    fn from_ticket(ticket: &Ticket) -> Result<Self, time::error::Format> {
        Ok(Self {
            id: ticket.id().as_uuid().to_string(),
            opened_by: ticket.opened_by().as_uuid().to_string(),
            assigned_to: ticket.assigned_to().map(|id| id.as_uuid().to_string()),
            title: ticket.title().as_str().to_owned(),
            description: ticket.description().as_str().to_owned(),
            status: ticket.status().as_str(),
            created_at: format_time(ticket.created_at())?,
            updated_at: format_time(ticket.updated_at())?,
            resolved_at: ticket.resolved_at().map(format_time).transpose()?,
            closed_at: ticket.closed_at().map(format_time).transpose()?,
        })
    }
}

fn format_time(time: OffsetDateTime) -> Result<String, time::error::Format> {
    time.format(&Rfc3339)
}

fn unavailable(cause: impl Error + Send + Sync + 'static) -> TicketStoreError {
    TicketStoreError::Unavailable(Box::new(cause))
}
