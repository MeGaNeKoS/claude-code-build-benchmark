use std::{
    error::Error,
    fmt::{Display, Formatter},
};

use uuid::Uuid;

use crate::pkg::clock::UtcMillis;

#[derive(Clone, Eq, Hash, PartialEq)]
pub struct Email(String);

impl Email {
    pub fn parse(value: &str) -> Result<Self, AccountValueError> {
        let trimmed = value.trim();
        if !trimmed.is_ascii()
            || trimmed.len() > 254
            || !email_address::EmailAddress::is_valid(trimmed)
        {
            return Err(AccountValueError::Email);
        }
        Ok(Self(trimmed.to_ascii_lowercase()))
    }

    pub fn parse_stored(value: &str) -> Result<Self, AccountValueError> {
        let email = Self::parse(value)?;
        if email.0 != value {
            return Err(AccountValueError::StoredAccount);
        }
        Ok(email)
    }

    pub fn as_str(&self) -> &str {
        &self.0
    }
}

pub struct Password(String);

impl Password {
    pub fn parse(value: String) -> Result<Self, AccountValueError> {
        let character_count = value.chars().count();
        if !(15..=128).contains(&character_count) {
            return Err(AccountValueError::Password);
        }
        Ok(Self(value))
    }

    pub(crate) fn for_dummy_password_check() -> Self {
        Self("ticket-desk-dummy-password".to_owned())
    }

    pub(crate) fn duplicate_for_reconciliation(&self) -> Self {
        Self(self.0.clone())
    }

    pub fn as_bytes(&self) -> &[u8] {
        self.0.as_bytes()
    }
}

#[derive(Clone, Eq, PartialEq)]
pub struct PasswordHash(String);

impl PasswordHash {
    pub(crate) fn from_encoded(value: String) -> Result<Self, AccountValueError> {
        if value.is_empty() {
            return Err(AccountValueError::StoredAccount);
        }
        Ok(Self(value))
    }

    pub fn as_str(&self) -> &str {
        &self.0
    }
}

#[derive(Clone, Copy, Eq, Hash, PartialEq)]
pub struct AccountId(Uuid);

impl AccountId {
    pub fn new() -> Self {
        Self(Uuid::new_v4())
    }

    pub fn parse_stored(value: &str) -> Result<Self, AccountValueError> {
        let id = Uuid::parse_str(value).map_err(|_| AccountValueError::StoredAccount)?;
        if id.hyphenated().to_string() != value || id.get_version_num() != 4 {
            return Err(AccountValueError::StoredAccount);
        }
        Ok(Self(id))
    }

    pub fn as_uuid(self) -> Uuid {
        self.0
    }
}

impl Default for AccountId {
    fn default() -> Self {
        Self::new()
    }
}

#[derive(Clone, Copy, Eq, PartialEq)]
pub enum AccountRole {
    Customer,
    Agent,
}

impl AccountRole {
    pub fn from_stored(value: &str) -> Result<Self, AccountValueError> {
        match value {
            "customer" => Ok(Self::Customer),
            "agent" => Ok(Self::Agent),
            _ => Err(AccountValueError::StoredAccount),
        }
    }
}

#[derive(Clone, Eq, PartialEq)]
pub struct SessionTokenDigest([u8; 32]);

impl SessionTokenDigest {
    pub(crate) fn from_bytes(bytes: [u8; 32]) -> Self {
        Self(bytes)
    }

    pub fn as_bytes(&self) -> &[u8; 32] {
        &self.0
    }
}

pub struct BearerToken(String);

impl BearerToken {
    pub(crate) fn from_encoded(value: String) -> Self {
        Self(value)
    }

    pub fn expose(&self) -> &str {
        &self.0
    }
}

pub struct NewAccount {
    pub id: AccountId,
    pub email: Email,
    pub password_hash: PasswordHash,
    pub created_at: UtcMillis,
}

impl NewAccount {
    pub fn customer(
        id: AccountId,
        email: Email,
        password_hash: PasswordHash,
        created_at: UtcMillis,
    ) -> Self {
        Self {
            id,
            email,
            password_hash,
            created_at,
        }
    }

    pub fn agent(
        id: AccountId,
        email: Email,
        password_hash: PasswordHash,
        created_at: UtcMillis,
    ) -> Self {
        Self {
            id,
            email,
            password_hash,
            created_at,
        }
    }
}

pub struct AccountRecord {
    pub id: AccountId,
    pub email: Email,
    pub role: AccountRole,
    pub password_hash: PasswordHash,
}

#[derive(Clone, Copy, Eq, PartialEq)]
pub struct AccountActor {
    pub id: AccountId,
    pub role: AccountRole,
}

pub struct SessionIssue {
    pub digest: SessionTokenDigest,
    pub account_id: AccountId,
    pub issued_at: UtcMillis,
    pub expires_at: UtcMillis,
    pub maximum_active_sessions: i64,
}

pub struct SessionRecord {
    pub actor: AccountActor,
    pub expires_at: UtcMillis,
}

pub struct SessionGrant {
    pub token: BearerToken,
    pub expires_at: UtcMillis,
}

pub struct AuthenticatedSession {
    pub actor: AccountActor,
    pub(crate) digest: SessionTokenDigest,
}

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub enum AccountValueError {
    Email,
    Password,
    StoredAccount,
}

impl Display for AccountValueError {
    fn fmt(&self, formatter: &mut Formatter<'_>) -> std::fmt::Result {
        match self {
            Self::Email => formatter.write_str("email address is invalid"),
            Self::Password => formatter.write_str("password length is invalid"),
            Self::StoredAccount => formatter.write_str("stored account data is invalid"),
        }
    }
}

impl Error for AccountValueError {}

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub enum CredentialError {
    Busy,
    RandomSourceFailed,
    PasswordHashFailed,
    InvalidStoredPasswordHash,
    WorkerFailed,
    DummyHashUnavailable,
    MalformedToken,
}

impl Display for CredentialError {
    fn fmt(&self, formatter: &mut Formatter<'_>) -> std::fmt::Result {
        formatter.write_str(match self {
            Self::Busy => "password worker capacity is full",
            Self::RandomSourceFailed => "operating system random source failed",
            Self::PasswordHashFailed => "password hashing failed",
            Self::InvalidStoredPasswordHash => "stored password hash is invalid",
            Self::WorkerFailed => "password worker failed",
            Self::DummyHashUnavailable => "dummy password hash is unavailable",
            Self::MalformedToken => "bearer token is malformed",
        })
    }
}

impl Error for CredentialError {}

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub enum RepositoryError {
    Unavailable,
    InvalidData,
    EmailAlreadyUsed,
    AgentAlreadyExists,
}

impl Display for RepositoryError {
    fn fmt(&self, formatter: &mut Formatter<'_>) -> std::fmt::Result {
        formatter.write_str(match self {
            Self::Unavailable => "account storage is unavailable",
            Self::InvalidData => "account storage contains invalid data",
            Self::EmailAlreadyUsed => "configured agent email is already used",
            Self::AgentAlreadyExists => "an agent account already exists",
        })
    }
}

impl Error for RepositoryError {}
