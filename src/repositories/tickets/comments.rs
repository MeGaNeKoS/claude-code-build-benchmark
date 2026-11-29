use std::error::Error;

use sqlx::SqlitePool;
use uuid::Uuid;

use crate::services::accounts::account::Role;
use crate::services::tickets::comment::{Comment, CommentBody, CommentId, StoredComment};
use crate::services::tickets::store::TicketStoreError;
use crate::services::tickets::ticket::TicketId;

use super::{format_time, parse_account_id, parse_time, unavailable};

const INSERT_COMMENT_SQL: &str = "INSERT INTO comments \
     (id, ticket_id, author_id, author_role, body, created_at) \
     VALUES (?, ?, ?, ?, ?, ?)";
const TOUCH_TICKET_SQL: &str = "UPDATE tickets SET updated_at = ? WHERE id = ?";
const HAS_COMMENT_SQL: &str =
    "SELECT EXISTS (SELECT 1 FROM comments WHERE ticket_id = ? AND id = ?)";
const LIST_COMMENTS_SQL: &str = "SELECT id, ticket_id, author_id, author_role, body, created_at \
     FROM comments WHERE ticket_id = ? ORDER BY id ASC LIMIT ?";
const LIST_COMMENTS_AFTER_SQL: &str = "SELECT id, ticket_id, author_id, author_role, body, created_at \
     FROM comments WHERE ticket_id = ? AND id > ? ORDER BY id ASC LIMIT ?";

pub struct CommentRow {
    id: String,
    ticket_id: String,
    author_id: String,
    author_role: &'static str,
    body: String,
    created_at: String,
}

impl CommentRow {
    pub fn from_comment(comment: &Comment) -> Result<Self, time::error::Format> {
        Ok(Self {
            id: comment.id().as_uuid().to_string(),
            ticket_id: comment.ticket_id().as_uuid().to_string(),
            author_id: comment.author_id().as_uuid().to_string(),
            author_role: comment.author_role().as_str(),
            body: comment.body().as_str().to_owned(),
            created_at: format_time(comment.created_at())?,
        })
    }
}

pub async fn insert_comment(pool: &SqlitePool, row: CommentRow) -> Result<(), TicketStoreError> {
    let mut transaction = pool.begin().await.map_err(unavailable)?;
    sqlx::query(INSERT_COMMENT_SQL)
        .bind(&row.id)
        .bind(&row.ticket_id)
        .bind(row.author_id)
        .bind(row.author_role)
        .bind(row.body)
        .bind(&row.created_at)
        .execute(&mut *transaction)
        .await
        .map_err(unavailable)?;
    sqlx::query(TOUCH_TICKET_SQL)
        .bind(row.created_at)
        .bind(row.ticket_id)
        .execute(&mut *transaction)
        .await
        .map_err(unavailable)?;
    transaction.commit().await.map_err(unavailable)
}

pub async fn has_comment(
    pool: &SqlitePool,
    ticket_id: TicketId,
    id: CommentId,
) -> Result<bool, TicketStoreError> {
    sqlx::query_scalar::<_, bool>(HAS_COMMENT_SQL)
        .bind(ticket_id.as_uuid().to_string())
        .bind(id.as_uuid().to_string())
        .fetch_one(pool)
        .await
        .map_err(unavailable)
}

pub async fn list_comments(
    pool: &SqlitePool,
    ticket_id: TicketId,
    after: Option<CommentId>,
    fetch_count: u32,
) -> Result<Vec<Comment>, TicketStoreError> {
    let ticket = ticket_id.as_uuid().to_string();
    let fetch_count = i64::from(fetch_count);
    let records = match after {
        Some(after) => {
            sqlx::query_as::<_, CommentRecord>(LIST_COMMENTS_AFTER_SQL)
                .bind(ticket)
                .bind(after.as_uuid().to_string())
                .bind(fetch_count)
                .fetch_all(pool)
                .await
        }
        None => {
            sqlx::query_as::<_, CommentRecord>(LIST_COMMENTS_SQL)
                .bind(ticket)
                .bind(fetch_count)
                .fetch_all(pool)
                .await
        }
    }
    .map_err(unavailable)?;
    records.into_iter().map(decode_comment).collect()
}

#[derive(sqlx::FromRow)]
struct CommentRecord {
    id: String,
    ticket_id: String,
    author_id: String,
    author_role: String,
    body: String,
    created_at: String,
}

fn decode_comment(record: CommentRecord) -> Result<Comment, TicketStoreError> {
    let stored = decode_stored_comment(record).map_err(TicketStoreError::Unavailable)?;
    Ok(Comment::from_stored(stored))
}

fn decode_stored_comment(
    record: CommentRecord,
) -> Result<StoredComment, Box<dyn Error + Send + Sync>> {
    Ok(StoredComment {
        id: CommentId::from(Uuid::parse_str(&record.id)?),
        ticket_id: TicketId::from(Uuid::parse_str(&record.ticket_id)?),
        author_id: parse_account_id(&record.author_id)?,
        author_role: parse_role(&record.author_role)?,
        body: CommentBody::parse(&record.body)?,
        created_at: parse_time(&record.created_at)?,
    })
}

fn parse_role(raw: &str) -> Result<Role, UnknownRole> {
    Role::parse(raw).ok_or_else(|| UnknownRole(raw.to_owned()))
}

#[derive(Debug, thiserror::Error)]
#[error("stored comment role `{0}` is not a known role")]
struct UnknownRole(String);
