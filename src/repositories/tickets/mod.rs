use sqlx::{Row, Sqlite, SqliteConnection, Transaction, sqlite::SqliteRow};

use crate::{
    infrastructure::sqlite::SqlitePool,
    pkg::clock::UtcMillis,
    services::{
        accounts::{AccountActor, AccountId, AccountRole},
        tickets::{
            CommentBody, CommentRecord, CommentRows, IdempotencyKey, NewComment, NewTicket,
            PageCursor, StoredTicketStatus, TicketDescription, TicketId, TicketRecord,
            TicketRepository, TicketRepositoryError, TicketRows, TicketTitle,
            TicketWriteTransaction,
        },
    },
};

pub struct SqliteTicketRepository {
    pool: SqlitePool,
}

impl SqliteTicketRepository {
    pub fn new(pool: SqlitePool) -> Self {
        Self { pool }
    }
}

impl TicketRepository for SqliteTicketRepository {
    fn find_visible_ticket(
        &self,
        actor: AccountActor,
        ticket_id: TicketId,
    ) -> crate::services::tickets::TicketFuture<
        '_,
        Result<Option<TicketRecord>, TicketRepositoryError>,
    > {
        Box::pin(async move {
            let row = if actor.role == AccountRole::Customer {
                sqlx::query("SELECT sequence, id, owner_id, title, description, status, assignee_id, created_at_ms, updated_at_ms, resolved_at_ms, creation_key FROM tickets WHERE id = ? AND owner_id = ?")
                    .bind(ticket_id.as_uuid().to_string())
                    .bind(actor.id.as_uuid().to_string())
                    .fetch_optional(&self.pool)
                    .await
            } else {
                sqlx::query("SELECT sequence, id, owner_id, title, description, status, assignee_id, created_at_ms, updated_at_ms, resolved_at_ms, creation_key FROM tickets WHERE id = ?")
                    .bind(ticket_id.as_uuid().to_string())
                    .fetch_optional(&self.pool)
                    .await
            };
            row.map_err(|_| TicketRepositoryError::Unavailable)?
                .map(ticket_from_row)
                .transpose()
        })
    }

    fn list_visible_tickets(
        &self,
        actor: AccountActor,
        after: Option<PageCursor>,
        limit: u16,
    ) -> crate::services::tickets::TicketFuture<'_, Result<TicketRows, TicketRepositoryError>> {
        Box::pin(async move {
            let rows = if actor.role == AccountRole::Customer {
                sqlx::query("SELECT sequence, id, owner_id, title, description, status, assignee_id, created_at_ms, updated_at_ms, resolved_at_ms, creation_key FROM tickets WHERE owner_id = ? AND (? IS NULL OR sequence < ?) ORDER BY sequence DESC LIMIT ?")
                    .bind(actor.id.as_uuid().to_string())
                    .bind(after.map(PageCursor::sequence))
                    .bind(after.map(PageCursor::sequence))
                    .bind(i64::from(limit) + 1)
                    .fetch_all(&self.pool)
                    .await
            } else {
                sqlx::query("SELECT sequence, id, owner_id, title, description, status, assignee_id, created_at_ms, updated_at_ms, resolved_at_ms, creation_key FROM tickets WHERE (? IS NULL OR sequence < ?) ORDER BY sequence DESC LIMIT ?")
                    .bind(after.map(PageCursor::sequence))
                    .bind(after.map(PageCursor::sequence))
                    .bind(i64::from(limit) + 1)
                    .fetch_all(&self.pool)
                    .await
            };
            let rows = rows.map_err(|_| TicketRepositoryError::Unavailable)?;
            let mut items = rows
                .into_iter()
                .map(ticket_from_row)
                .collect::<Result<Vec<_>, _>>()?;
            let has_more = items.len() > usize::from(limit);
            if has_more {
                items.pop();
            }
            Ok(TicketRows { items, has_more })
        })
    }

    fn list_visible_comments(
        &self,
        actor: AccountActor,
        ticket_id: TicketId,
        after: Option<PageCursor>,
        limit: u16,
    ) -> crate::services::tickets::TicketFuture<
        '_,
        Result<Option<(TicketRecord, CommentRows)>, TicketRepositoryError>,
    > {
        Box::pin(async move {
            let mut transaction = self
                .pool
                .begin()
                .await
                .map_err(|_| TicketRepositoryError::Unavailable)?;
            let ticket_row = if actor.role == AccountRole::Customer {
                sqlx::query("SELECT sequence, id, owner_id, title, description, status, assignee_id, created_at_ms, updated_at_ms, resolved_at_ms, creation_key FROM tickets WHERE id = ? AND owner_id = ?")
                    .bind(ticket_id.as_uuid().to_string())
                    .bind(actor.id.as_uuid().to_string())
                    .fetch_optional(&mut *transaction)
                    .await
            } else {
                sqlx::query("SELECT sequence, id, owner_id, title, description, status, assignee_id, created_at_ms, updated_at_ms, resolved_at_ms, creation_key FROM tickets WHERE id = ?")
                    .bind(ticket_id.as_uuid().to_string())
                    .fetch_optional(&mut *transaction)
                    .await
            };
            let Some(ticket_row) = ticket_row.map_err(|_| TicketRepositoryError::Unavailable)?
            else {
                transaction
                    .commit()
                    .await
                    .map_err(|_| TicketRepositoryError::Unavailable)?;
                return Ok(None);
            };
            let ticket = ticket_from_row(ticket_row)?;
            let rows = sqlx::query("SELECT sequence, id, ticket_id, author_id, body, created_at_ms, idempotency_key FROM comments WHERE ticket_id = ? AND (? IS NULL OR sequence > ?) ORDER BY sequence ASC LIMIT ?")
                .bind(ticket_id.as_uuid().to_string())
                .bind(after.map(PageCursor::sequence))
                .bind(after.map(PageCursor::sequence))
                .bind(i64::from(limit) + 1)
                .fetch_all(&mut *transaction)
                .await
                .map_err(|_| TicketRepositoryError::Unavailable)?;
            transaction
                .commit()
                .await
                .map_err(|_| TicketRepositoryError::Unavailable)?;
            let mut items = rows
                .into_iter()
                .map(comment_from_row)
                .collect::<Result<Vec<_>, _>>()?;
            let has_more = items.len() > usize::from(limit);
            if has_more {
                items.pop();
            }
            Ok(Some((ticket, CommentRows { items, has_more })))
        })
    }

    fn begin_write(
        &self,
    ) -> crate::services::tickets::TicketFuture<
        '_,
        Result<Box<dyn TicketWriteTransaction>, TicketRepositoryError>,
    > {
        Box::pin(async move {
            let transaction = self
                .pool
                .begin_with("BEGIN IMMEDIATE")
                .await
                .map_err(|_| TicketRepositoryError::Unavailable)?;
            Ok(Box::new(SqliteTicketTransaction {
                transaction: Some(transaction),
            }) as Box<dyn TicketWriteTransaction>)
        })
    }
}

struct SqliteTicketTransaction {
    transaction: Option<Transaction<'static, Sqlite>>,
}

impl SqliteTicketTransaction {
    fn connection(&mut self) -> Result<&mut SqliteConnection, TicketRepositoryError> {
        self.transaction
            .as_deref_mut()
            .ok_or(TicketRepositoryError::Unavailable)
    }
}

impl TicketWriteTransaction for SqliteTicketTransaction {
    fn find_visible_ticket(
        &mut self,
        actor: AccountActor,
        ticket_id: TicketId,
    ) -> crate::services::tickets::TicketFuture<
        '_,
        Result<Option<TicketRecord>, TicketRepositoryError>,
    > {
        Box::pin(async move {
            let connection = self.connection()?;
            let row = if actor.role == AccountRole::Customer {
                sqlx::query("SELECT sequence, id, owner_id, title, description, status, assignee_id, created_at_ms, updated_at_ms, resolved_at_ms, creation_key FROM tickets WHERE id = ? AND owner_id = ?")
                    .bind(ticket_id.as_uuid().to_string())
                    .bind(actor.id.as_uuid().to_string())
                    .fetch_optional(&mut *connection)
                    .await
            } else {
                sqlx::query("SELECT sequence, id, owner_id, title, description, status, assignee_id, created_at_ms, updated_at_ms, resolved_at_ms, creation_key FROM tickets WHERE id = ?")
                    .bind(ticket_id.as_uuid().to_string())
                    .fetch_optional(&mut *connection)
                    .await
            };
            row.map_err(|_| TicketRepositoryError::Unavailable)?
                .map(ticket_from_row)
                .transpose()
        })
    }

    fn find_creation_replay(
        &mut self,
        owner_id: AccountId,
        key: IdempotencyKey,
    ) -> crate::services::tickets::TicketFuture<
        '_,
        Result<Option<TicketRecord>, TicketRepositoryError>,
    > {
        Box::pin(async move {
            let connection = self.connection()?;
            sqlx::query("SELECT sequence, id, owner_id, title, description, status, assignee_id, created_at_ms, updated_at_ms, resolved_at_ms, creation_key FROM tickets WHERE owner_id = ? AND creation_key = ?")
            .bind(owner_id.as_uuid().to_string())
            .bind(key.as_uuid().to_string())
            .fetch_optional(&mut *connection)
            .await
            .map_err(|_| TicketRepositoryError::Unavailable)?
            .map(ticket_from_row)
            .transpose()
        })
    }

    fn find_comment_replay(
        &mut self,
        ticket_id: TicketId,
        author_id: AccountId,
        key: IdempotencyKey,
    ) -> crate::services::tickets::TicketFuture<
        '_,
        Result<Option<CommentRecord>, TicketRepositoryError>,
    > {
        Box::pin(async move {
            let connection = self.connection()?;
            sqlx::query("SELECT sequence, id, ticket_id, author_id, body, created_at_ms, idempotency_key FROM comments WHERE ticket_id = ? AND author_id = ? AND idempotency_key = ?")
                .bind(ticket_id.as_uuid().to_string())
                .bind(author_id.as_uuid().to_string())
                .bind(key.as_uuid().to_string())
                .fetch_optional(&mut *connection)
                .await
                .map_err(|_| TicketRepositoryError::Unavailable)?
                .map(comment_from_row)
                .transpose()
        })
    }

    fn insert_ticket(
        &mut self,
        ticket: NewTicket,
    ) -> crate::services::tickets::TicketFuture<'_, Result<TicketRecord, TicketRepositoryError>>
    {
        Box::pin(async move {
            let connection = self.connection()?;
            let result = sqlx::query(
                "INSERT INTO tickets (id, owner_id, title, description, status, assignee_id, created_at_ms, updated_at_ms, resolved_at_ms, creation_key) VALUES (?, ?, ?, ?, 'open', NULL, ?, ?, NULL, ?)",
            )
            .bind(ticket.id.as_uuid().to_string())
            .bind(ticket.owner_id.as_uuid().to_string())
            .bind(ticket.title.as_str())
            .bind(ticket.description.as_str())
            .bind(ticket.created_at.as_i64())
            .bind(ticket.created_at.as_i64())
            .bind(ticket.creation_key.as_uuid().to_string())
            .execute(&mut *connection)
            .await
            .map_err(map_write_error)?;
            Ok(TicketRecord {
                sequence: result.last_insert_rowid(),
                id: ticket.id,
                owner_id: ticket.owner_id,
                title: ticket.title,
                description: ticket.description,
                status: StoredTicketStatus::Open,
                assignee_id: None,
                created_at: ticket.created_at,
                updated_at: ticket.created_at,
                resolved_at: None,
                creation_key: ticket.creation_key,
            })
        })
    }

    fn insert_comment(
        &mut self,
        comment: NewComment,
    ) -> crate::services::tickets::TicketFuture<'_, Result<CommentRecord, TicketRepositoryError>>
    {
        Box::pin(async move {
            let connection = self.connection()?;
            let result = sqlx::query(
                "INSERT INTO comments (id, ticket_id, author_id, body, created_at_ms, idempotency_key) VALUES (?, ?, ?, ?, ?, ?)",
            )
            .bind(comment.id.hyphenated().to_string())
            .bind(comment.ticket_id.as_uuid().to_string())
            .bind(comment.author_id.as_uuid().to_string())
            .bind(comment.body.as_str())
            .bind(comment.created_at.as_i64())
            .bind(comment.idempotency_key.as_uuid().to_string())
            .execute(&mut *connection)
            .await
            .map_err(map_write_error)?;
            Ok(CommentRecord {
                sequence: result.last_insert_rowid(),
                id: comment.id,
                ticket_id: comment.ticket_id,
                author_id: comment.author_id,
                body: comment.body,
                created_at: comment.created_at,
                idempotency_key: comment.idempotency_key,
            })
        })
    }

    fn update_ticket(
        &mut self,
        ticket: &TicketRecord,
    ) -> crate::services::tickets::TicketFuture<'_, Result<(), TicketRepositoryError>> {
        let ticket = ticket.clone();
        Box::pin(async move {
            let connection = self.connection()?;
            let result = sqlx::query(
                "UPDATE tickets SET status = ?, assignee_id = ?, updated_at_ms = ?, resolved_at_ms = ? WHERE id = ?",
            )
            .bind(ticket.status.as_str())
            .bind(ticket.assignee_id.map(|id| id.as_uuid().to_string()))
            .bind(ticket.updated_at.as_i64())
            .bind(ticket.resolved_at.map(UtcMillis::as_i64))
            .bind(ticket.id.as_uuid().to_string())
            .execute(&mut *connection)
            .await
            .map_err(map_write_error)?;
            if result.rows_affected() != 1 {
                return Err(TicketRepositoryError::InvalidData);
            }
            Ok(())
        })
    }

    fn commit(
        mut self: Box<Self>,
    ) -> std::pin::Pin<
        Box<dyn std::future::Future<Output = Result<(), TicketRepositoryError>> + Send>,
    > {
        Box::pin(async move {
            let transaction = self
                .transaction
                .take()
                .ok_or(TicketRepositoryError::Unavailable)?;
            transaction
                .commit()
                .await
                .map_err(|_| TicketRepositoryError::Unavailable)
        })
    }
}

fn ticket_from_row(row: SqliteRow) -> Result<TicketRecord, TicketRepositoryError> {
    let sequence = row.try_get::<i64, _>("sequence").map_err(invalid_data)?;
    if sequence <= 0 {
        return Err(TicketRepositoryError::InvalidData);
    }
    let id = row.try_get::<String, _>("id").map_err(invalid_data)?;
    let owner_id = row.try_get::<String, _>("owner_id").map_err(invalid_data)?;
    let title = row.try_get::<String, _>("title").map_err(invalid_data)?;
    let description = row
        .try_get::<String, _>("description")
        .map_err(invalid_data)?;
    let status = row.try_get::<String, _>("status").map_err(invalid_data)?;
    let assignee_id = row
        .try_get::<Option<String>, _>("assignee_id")
        .map_err(invalid_data)?;
    let created_at = row
        .try_get::<i64, _>("created_at_ms")
        .map_err(invalid_data)?;
    let updated_at = row
        .try_get::<i64, _>("updated_at_ms")
        .map_err(invalid_data)?;
    let resolved_at = row
        .try_get::<Option<i64>, _>("resolved_at_ms")
        .map_err(invalid_data)?;
    let creation_key = row
        .try_get::<String, _>("creation_key")
        .map_err(invalid_data)?;
    let title_value = TicketTitle::parse(&title).map_err(invalid_value)?;
    let description_value = TicketDescription::parse(&description).map_err(invalid_value)?;
    if title_value.as_str() != title || description_value.as_str() != description {
        return Err(TicketRepositoryError::InvalidData);
    }
    let status = StoredTicketStatus::parse(&status).map_err(invalid_value)?;
    let assignee_id = assignee_id
        .map(|id| AccountId::parse_stored(&id).map_err(|_| TicketRepositoryError::InvalidData))
        .transpose()?;
    let resolved_at = resolved_at
        .map(UtcMillis::from_database)
        .transpose()
        .map_err(|_| TicketRepositoryError::InvalidData)?;
    let record = TicketRecord {
        sequence,
        id: TicketId::parse(&id).map_err(invalid_value)?,
        owner_id: AccountId::parse_stored(&owner_id)
            .map_err(|_| TicketRepositoryError::InvalidData)?,
        title: title_value,
        description: description_value,
        status,
        assignee_id,
        created_at: UtcMillis::from_database(created_at)
            .map_err(|_| TicketRepositoryError::InvalidData)?,
        updated_at: UtcMillis::from_database(updated_at)
            .map_err(|_| TicketRepositoryError::InvalidData)?,
        resolved_at,
        creation_key: IdempotencyKey::parse(&creation_key).map_err(invalid_value)?,
    };
    let consistent = match record.status {
        StoredTicketStatus::Open => record.assignee_id.is_none() && record.resolved_at.is_none(),
        StoredTicketStatus::InProgress => {
            record.assignee_id.is_some() && record.resolved_at.is_none()
        }
        StoredTicketStatus::Resolved => {
            record.assignee_id.is_some() && record.resolved_at.is_some()
        }
    };
    if !consistent || record.updated_at < record.created_at {
        return Err(TicketRepositoryError::InvalidData);
    }
    Ok(record)
}

fn comment_from_row(row: SqliteRow) -> Result<CommentRecord, TicketRepositoryError> {
    let sequence = row.try_get::<i64, _>("sequence").map_err(invalid_data)?;
    if sequence <= 0 {
        return Err(TicketRepositoryError::InvalidData);
    }
    let id = row.try_get::<String, _>("id").map_err(invalid_data)?;
    let ticket_id = row
        .try_get::<String, _>("ticket_id")
        .map_err(invalid_data)?;
    let author_id = row
        .try_get::<String, _>("author_id")
        .map_err(invalid_data)?;
    let body = row.try_get::<String, _>("body").map_err(invalid_data)?;
    let created_at = row
        .try_get::<i64, _>("created_at_ms")
        .map_err(invalid_data)?;
    let idempotency_key = row
        .try_get::<String, _>("idempotency_key")
        .map_err(invalid_data)?;
    let body_value = CommentBody::parse(&body).map_err(invalid_value)?;
    if body_value.as_str() != body {
        return Err(TicketRepositoryError::InvalidData);
    }
    let parsed_id = uuid::Uuid::parse_str(&id).map_err(|_| TicketRepositoryError::InvalidData)?;
    if parsed_id.hyphenated().to_string() != id || parsed_id.get_version_num() != 4 {
        return Err(TicketRepositoryError::InvalidData);
    }
    Ok(CommentRecord {
        sequence,
        id: parsed_id,
        ticket_id: TicketId::parse(&ticket_id).map_err(invalid_value)?,
        author_id: AccountId::parse_stored(&author_id)
            .map_err(|_| TicketRepositoryError::InvalidData)?,
        body: body_value,
        created_at: UtcMillis::from_database(created_at)
            .map_err(|_| TicketRepositoryError::InvalidData)?,
        idempotency_key: IdempotencyKey::parse(&idempotency_key).map_err(invalid_value)?,
    })
}

fn invalid_data(_: sqlx::Error) -> TicketRepositoryError {
    TicketRepositoryError::InvalidData
}

fn invalid_value(_: crate::services::tickets::TicketValueError) -> TicketRepositoryError {
    TicketRepositoryError::InvalidData
}

fn map_write_error(error: sqlx::Error) -> TicketRepositoryError {
    if error
        .as_database_error()
        .is_some_and(|database_error| database_error.is_unique_violation())
    {
        TicketRepositoryError::Conflict
    } else {
        TicketRepositoryError::Unavailable
    }
}
