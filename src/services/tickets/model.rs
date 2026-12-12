use std::{
    error::Error,
    fmt::{Display, Formatter},
};

use base64::{Engine, engine::general_purpose::URL_SAFE_NO_PAD};
use uuid::Uuid;

use crate::{pkg::clock::UtcMillis, services::accounts::AccountId};

const MAXIMUM_TITLE_CHARACTERS: usize = 200;
const MAXIMUM_DESCRIPTION_CHARACTERS: usize = 10_000;
const MAXIMUM_COMMENT_CHARACTERS: usize = 4_000;
const CLOSURE_WINDOW_MILLISECONDS: i64 = 7 * 24 * 60 * 60 * 1000;

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub enum TicketValueError {
    EmptyText,
    TextTooLong,
    InvalidIdentifier,
    InvalidCursor,
}

impl Display for TicketValueError {
    fn fmt(&self, formatter: &mut Formatter<'_>) -> std::fmt::Result {
        formatter.write_str(match self {
            Self::EmptyText => "text must not be empty",
            Self::TextTooLong => "text exceeds its character limit",
            Self::InvalidIdentifier => "identifier is invalid",
            Self::InvalidCursor => "cursor is invalid",
        })
    }
}

impl Error for TicketValueError {}

#[derive(Clone, Eq, PartialEq)]
pub struct TicketTitle(String);

impl TicketTitle {
    pub fn parse(value: &str) -> Result<Self, TicketValueError> {
        normalized_text(value, MAXIMUM_TITLE_CHARACTERS).map(Self)
    }

    pub fn as_str(&self) -> &str {
        &self.0
    }
}

#[derive(Clone, Eq, PartialEq)]
pub struct TicketDescription(String);

impl TicketDescription {
    pub fn parse(value: &str) -> Result<Self, TicketValueError> {
        normalized_text(value, MAXIMUM_DESCRIPTION_CHARACTERS).map(Self)
    }

    pub fn as_str(&self) -> &str {
        &self.0
    }
}

#[derive(Clone, Eq, PartialEq)]
pub struct CommentBody(String);

impl CommentBody {
    pub fn parse(value: &str) -> Result<Self, TicketValueError> {
        normalized_text(value, MAXIMUM_COMMENT_CHARACTERS).map(Self)
    }

    pub fn as_str(&self) -> &str {
        &self.0
    }
}

fn normalized_text(value: &str, maximum_characters: usize) -> Result<String, TicketValueError> {
    let normalized = value.trim();
    if normalized.is_empty() {
        return Err(TicketValueError::EmptyText);
    }
    if normalized.chars().count() > maximum_characters {
        return Err(TicketValueError::TextTooLong);
    }
    Ok(normalized.to_owned())
}

#[derive(Clone, Copy, Eq, Hash, PartialEq)]
pub struct TicketId(Uuid);

impl TicketId {
    pub fn new() -> Self {
        Self(Uuid::new_v4())
    }

    pub fn parse(value: &str) -> Result<Self, TicketValueError> {
        let id = Uuid::parse_str(value).map_err(|_| TicketValueError::InvalidIdentifier)?;
        if id.hyphenated().to_string() != value || id.get_version_num() != 4 {
            return Err(TicketValueError::InvalidIdentifier);
        }
        Ok(Self(id))
    }

    pub fn as_uuid(self) -> Uuid {
        self.0
    }
}

impl Default for TicketId {
    fn default() -> Self {
        Self::new()
    }
}

#[derive(Clone, Copy, Eq, Hash, PartialEq)]
pub struct IdempotencyKey(Uuid);

impl IdempotencyKey {
    pub fn parse(value: &str) -> Result<Self, TicketValueError> {
        let id = Uuid::parse_str(value).map_err(|_| TicketValueError::InvalidIdentifier)?;
        if id.hyphenated().to_string() != value || id.get_version_num() != 4 {
            return Err(TicketValueError::InvalidIdentifier);
        }
        Ok(Self(id))
    }

    pub fn as_uuid(self) -> Uuid {
        self.0
    }
}

#[derive(Clone, Copy, Eq, PartialEq)]
pub enum StoredTicketStatus {
    Open,
    InProgress,
    Resolved,
}

impl StoredTicketStatus {
    pub fn parse(value: &str) -> Result<Self, TicketValueError> {
        match value {
            "open" => Ok(Self::Open),
            "in_progress" => Ok(Self::InProgress),
            "resolved" => Ok(Self::Resolved),
            _ => Err(TicketValueError::InvalidIdentifier),
        }
    }

    pub fn as_str(self) -> &'static str {
        match self {
            Self::Open => "open",
            Self::InProgress => "in_progress",
            Self::Resolved => "resolved",
        }
    }
}

#[derive(Clone, Copy, Eq, PartialEq)]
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

#[derive(Clone, Eq, PartialEq)]
pub struct TicketRecord {
    pub sequence: i64,
    pub id: TicketId,
    pub owner_id: AccountId,
    pub title: TicketTitle,
    pub description: TicketDescription,
    pub status: StoredTicketStatus,
    pub assignee_id: Option<AccountId>,
    pub created_at: UtcMillis,
    pub updated_at: UtcMillis,
    pub resolved_at: Option<UtcMillis>,
    pub creation_key: IdempotencyKey,
}

pub struct NewTicket {
    pub id: TicketId,
    pub owner_id: AccountId,
    pub title: TicketTitle,
    pub description: TicketDescription,
    pub created_at: UtcMillis,
    pub creation_key: IdempotencyKey,
}

#[derive(Clone, Eq, PartialEq)]
pub struct TicketView {
    pub record: TicketRecord,
    pub status: TicketStatus,
    pub effective_updated_at: UtcMillis,
    pub closed_at: Option<UtcMillis>,
}

#[derive(Clone, Eq, PartialEq)]
pub struct CommentRecord {
    pub sequence: i64,
    pub id: Uuid,
    pub ticket_id: TicketId,
    pub author_id: AccountId,
    pub body: CommentBody,
    pub created_at: UtcMillis,
    pub idempotency_key: IdempotencyKey,
}

pub struct NewComment {
    pub id: Uuid,
    pub ticket_id: TicketId,
    pub author_id: AccountId,
    pub body: CommentBody,
    pub created_at: UtcMillis,
    pub idempotency_key: IdempotencyKey,
}

#[derive(Clone, Copy, Eq, PartialEq)]
pub struct PageCursor(i64);

impl PageCursor {
    pub fn parse(value: &str) -> Result<Self, TicketValueError> {
        if value.len() > 32 {
            return Err(TicketValueError::InvalidCursor);
        }
        let bytes = URL_SAFE_NO_PAD
            .decode(value)
            .map_err(|_| TicketValueError::InvalidCursor)?;
        let bytes: [u8; 8] = bytes
            .try_into()
            .map_err(|_| TicketValueError::InvalidCursor)?;
        let sequence = i64::from_be_bytes(bytes);
        if sequence <= 0 || URL_SAFE_NO_PAD.encode(bytes) != value {
            return Err(TicketValueError::InvalidCursor);
        }
        Ok(Self(sequence))
    }

    pub fn from_sequence(sequence: i64) -> Result<Self, TicketValueError> {
        if sequence <= 0 {
            return Err(TicketValueError::InvalidCursor);
        }
        Ok(Self(sequence))
    }

    pub fn sequence(self) -> i64 {
        self.0
    }

    pub fn expose(self) -> String {
        URL_SAFE_NO_PAD.encode(self.0.to_be_bytes())
    }
}

pub struct TicketRows {
    pub items: Vec<TicketRecord>,
    pub has_more: bool,
}

pub struct CommentRows {
    pub items: Vec<CommentRecord>,
    pub has_more: bool,
}

pub struct TicketPage {
    pub items: Vec<TicketView>,
    pub next_cursor: Option<PageCursor>,
}

pub struct CommentPage {
    pub items: Vec<CommentRecord>,
    pub next_cursor: Option<PageCursor>,
}

pub(crate) const CLOSURE_WINDOW_MILLISECONDS_PUBLIC: i64 = CLOSURE_WINDOW_MILLISECONDS;
