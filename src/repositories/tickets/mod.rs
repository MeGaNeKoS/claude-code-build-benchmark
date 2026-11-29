use std::error::Error;

use sqlx::SqlitePool;
use time::OffsetDateTime;
use time::format_description::well_known::Rfc3339;
use uuid::Uuid;

use crate::services::accounts::account::AccountId;
use crate::services::accounts::store::StoreFuture;
use crate::services::tickets::comment::{Comment, CommentId};
use crate::services::tickets::description::Description;
use crate::services::tickets::store::{TicketStore, TicketStoreError};
use crate::services::tickets::ticket::{StoredTicket, Ticket, TicketId, TicketScope, TicketStatus};
use crate::services::tickets::title::Title;

use comments::CommentRow;

mod comments;

const INSERT_TICKET_SQL: &str = "INSERT INTO tickets \
     (id, opened_by, assigned_to, title, description, status, created_at, updated_at, resolved_at, closed_at) \
     VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)";
const LIST_ALL_TICKETS_SQL: &str = "SELECT id, opened_by, assigned_to, title, description, status, \
     created_at, updated_at, resolved_at, closed_at \
     FROM tickets WHERE (? IS NULL OR id < ?) ORDER BY id DESC LIMIT ?";
const LIST_OPENED_TICKETS_SQL: &str = "SELECT id, opened_by, assigned_to, title, description, status, \
     created_at, updated_at, resolved_at, closed_at \
     FROM tickets WHERE opened_by = ? AND (? IS NULL OR id < ?) ORDER BY id DESC LIMIT ?";
const FIND_TICKET_SQL: &str = "SELECT id, opened_by, assigned_to, title, description, status, \
     created_at, updated_at, resolved_at, closed_at \
     FROM tickets WHERE id = ?";
const LIST_RESOLVED_BEFORE_SQL: &str = "SELECT id, opened_by, assigned_to, title, description, status, \
     created_at, updated_at, resolved_at, closed_at \
     FROM tickets WHERE status = 'resolved' AND julianday(resolved_at) <= julianday(?) \
     ORDER BY resolved_at, id LIMIT ?";
const UPDATE_TICKET_STATUS_SQL: &str = "UPDATE tickets SET status = ?, assigned_to = ?, updated_at = ?, \
     resolved_at = ?, closed_at = ? WHERE id = ? AND status = ?";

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

    fn insert_comment(&self, comment: &Comment) -> StoreFuture<'_, Result<(), TicketStoreError>> {
        let row = CommentRow::from_comment(comment);
        Box::pin(async move {
            let row = row.map_err(unavailable)?;
            comments::insert_comment(&self.pool, row).await
        })
    }

    fn has_comment(
        &self,
        ticket_id: TicketId,
        id: CommentId,
    ) -> StoreFuture<'_, Result<bool, TicketStoreError>> {
        Box::pin(comments::has_comment(&self.pool, ticket_id, id))
    }

    fn list_comments(
        &self,
        ticket_id: TicketId,
        after: Option<CommentId>,
        fetch_count: u32,
    ) -> StoreFuture<'_, Result<Vec<Comment>, TicketStoreError>> {
        Box::pin(comments::list_comments(
            &self.pool,
            ticket_id,
            after,
            fetch_count,
        ))
    }

    fn list_tickets(
        &self,
        scope: TicketScope,
        after: Option<TicketId>,
        fetch_count: u32,
    ) -> StoreFuture<'_, Result<Vec<Ticket>, TicketStoreError>> {
        Box::pin(async move {
            let after = after.map(|id| id.as_uuid().to_string());
            let fetch_count = i64::from(fetch_count);
            let records = match scope {
                TicketScope::All => {
                    sqlx::query_as::<_, TicketRecord>(LIST_ALL_TICKETS_SQL)
                        .bind(after.clone())
                        .bind(after)
                        .bind(fetch_count)
                        .fetch_all(&self.pool)
                        .await
                }
                TicketScope::OpenedBy(account_id) => {
                    sqlx::query_as::<_, TicketRecord>(LIST_OPENED_TICKETS_SQL)
                        .bind(account_id.as_uuid().to_string())
                        .bind(after.clone())
                        .bind(after)
                        .bind(fetch_count)
                        .fetch_all(&self.pool)
                        .await
                }
            }
            .map_err(unavailable)?;
            records.into_iter().map(decode_ticket).collect()
        })
    }

    fn find_ticket(
        &self,
        id: TicketId,
    ) -> StoreFuture<'_, Result<Option<Ticket>, TicketStoreError>> {
        Box::pin(async move {
            let record = sqlx::query_as::<_, TicketRecord>(FIND_TICKET_SQL)
                .bind(id.as_uuid().to_string())
                .fetch_optional(&self.pool)
                .await
                .map_err(unavailable)?;
            record.map(decode_ticket).transpose()
        })
    }

    fn list_resolved_before(
        &self,
        cutoff: OffsetDateTime,
        limit: u32,
    ) -> StoreFuture<'_, Result<Vec<Ticket>, TicketStoreError>> {
        Box::pin(async move {
            let cutoff = format_time(cutoff).map_err(unavailable)?;
            let records = sqlx::query_as::<_, TicketRecord>(LIST_RESOLVED_BEFORE_SQL)
                .bind(cutoff)
                .bind(i64::from(limit))
                .fetch_all(&self.pool)
                .await
                .map_err(unavailable)?;
            records.into_iter().map(decode_ticket).collect()
        })
    }

    fn update_ticket_status(
        &self,
        ticket: &Ticket,
        expected: TicketStatus,
    ) -> StoreFuture<'_, Result<bool, TicketStoreError>> {
        let row = TicketRow::from_ticket(ticket);
        Box::pin(async move {
            let row = row.map_err(unavailable)?;
            let result = sqlx::query(UPDATE_TICKET_STATUS_SQL)
                .bind(row.status)
                .bind(row.assigned_to)
                .bind(row.updated_at)
                .bind(row.resolved_at)
                .bind(row.closed_at)
                .bind(row.id)
                .bind(expected.as_str())
                .execute(&self.pool)
                .await
                .map_err(unavailable)?;
            Ok(result.rows_affected() == 1)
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

#[derive(sqlx::FromRow)]
struct TicketRecord {
    id: String,
    opened_by: String,
    assigned_to: Option<String>,
    title: String,
    description: String,
    status: String,
    created_at: String,
    updated_at: String,
    resolved_at: Option<String>,
    closed_at: Option<String>,
}

type DecodeFailure = Box<dyn Error + Send + Sync>;

fn decode_ticket(record: TicketRecord) -> Result<Ticket, TicketStoreError> {
    let stored = decode_stored_ticket(record).map_err(TicketStoreError::Unavailable)?;
    Ok(Ticket::from_stored(stored))
}

fn decode_stored_ticket(record: TicketRecord) -> Result<StoredTicket, DecodeFailure> {
    Ok(StoredTicket {
        id: TicketId::from(Uuid::parse_str(&record.id)?),
        opened_by: parse_account_id(&record.opened_by)?,
        assigned_to: record
            .assigned_to
            .as_deref()
            .map(parse_account_id)
            .transpose()?,
        title: Title::parse(&record.title)?,
        description: Description::parse(&record.description)?,
        status: TicketStatus::parse(&record.status)
            .ok_or_else(|| UnknownStatus(record.status.clone()))?,
        created_at: parse_time(&record.created_at)?,
        updated_at: parse_time(&record.updated_at)?,
        resolved_at: record.resolved_at.as_deref().map(parse_time).transpose()?,
        closed_at: record.closed_at.as_deref().map(parse_time).transpose()?,
    })
}

fn parse_account_id(raw: &str) -> Result<AccountId, uuid::Error> {
    Uuid::parse_str(raw).map(AccountId::from)
}

fn parse_time(raw: &str) -> Result<OffsetDateTime, time::error::Parse> {
    OffsetDateTime::parse(raw, &Rfc3339)
}

fn format_time(time: OffsetDateTime) -> Result<String, time::error::Format> {
    time.format(&Rfc3339)
}

fn unavailable(cause: impl Error + Send + Sync + 'static) -> TicketStoreError {
    TicketStoreError::Unavailable(Box::new(cause))
}

#[derive(Debug, thiserror::Error)]
#[error("stored ticket status `{0}` is not a known status")]
struct UnknownStatus(String);
