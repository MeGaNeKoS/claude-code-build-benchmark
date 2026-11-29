use std::error::Error;
use std::fmt;

use time::OffsetDateTime;
use uuid::Uuid;

use crate::services::accounts::account::{AccountId, Role};

use super::ticket::TicketId;

const MAX_COMMENT_CHARS: usize = 5_000;

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct CommentId(Uuid);

impl CommentId {
    pub fn new_v7() -> Self {
        Self(Uuid::now_v7())
    }

    pub fn as_uuid(&self) -> Uuid {
        self.0
    }
}

impl From<Uuid> for CommentId {
    fn from(id: Uuid) -> Self {
        Self(id)
    }
}

#[derive(Clone, Debug, PartialEq, Eq)]
pub struct CommentBody(String);

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum CommentBodyError {
    Empty,
    TooLong,
}

impl CommentBody {
    pub fn parse(raw: &str) -> Result<CommentBody, CommentBodyError> {
        let trimmed = raw.trim();
        if trimmed.is_empty() {
            return Err(CommentBodyError::Empty);
        }
        if trimmed.chars().count() > MAX_COMMENT_CHARS {
            return Err(CommentBodyError::TooLong);
        }
        Ok(CommentBody(trimmed.to_owned()))
    }

    pub fn as_str(&self) -> &str {
        &self.0
    }
}

impl fmt::Display for CommentBodyError {
    fn fmt(&self, formatter: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            Self::Empty => write!(formatter, "comment must not be empty"),
            Self::TooLong => write!(
                formatter,
                "comment must be at most {MAX_COMMENT_CHARS} characters"
            ),
        }
    }
}

impl Error for CommentBodyError {}

pub struct NewComment {
    pub id: CommentId,
    pub ticket_id: TicketId,
    pub author_id: AccountId,
    pub author_role: Role,
    pub body: CommentBody,
    pub created_at: OffsetDateTime,
}

#[derive(Debug)]
pub struct Comment {
    id: CommentId,
    ticket_id: TicketId,
    author_id: AccountId,
    author_role: Role,
    body: CommentBody,
    created_at: OffsetDateTime,
}

pub struct StoredComment {
    pub id: CommentId,
    pub ticket_id: TicketId,
    pub author_id: AccountId,
    pub author_role: Role,
    pub body: CommentBody,
    pub created_at: OffsetDateTime,
}

impl Comment {
    pub fn from_stored(stored: StoredComment) -> Comment {
        Comment {
            id: stored.id,
            ticket_id: stored.ticket_id,
            author_id: stored.author_id,
            author_role: stored.author_role,
            body: stored.body,
            created_at: stored.created_at,
        }
    }

    pub fn write(comment: NewComment) -> Comment {
        Comment {
            id: comment.id,
            ticket_id: comment.ticket_id,
            author_id: comment.author_id,
            author_role: comment.author_role,
            body: comment.body,
            created_at: comment.created_at,
        }
    }

    pub fn id(&self) -> CommentId {
        self.id
    }

    pub fn ticket_id(&self) -> TicketId {
        self.ticket_id
    }

    pub fn author_id(&self) -> AccountId {
        self.author_id
    }

    pub fn author_role(&self) -> Role {
        self.author_role
    }

    pub fn body(&self) -> &CommentBody {
        &self.body
    }

    pub fn created_at(&self) -> OffsetDateTime {
        self.created_at
    }
}
