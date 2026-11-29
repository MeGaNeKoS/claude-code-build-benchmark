use time::OffsetDateTime;
use uuid::Uuid;

use super::email::Email;

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct AccountId(Uuid);

impl AccountId {
    pub fn new_v7() -> Self {
        Self(Uuid::now_v7())
    }

    pub fn as_uuid(&self) -> Uuid {
        self.0
    }
}

impl From<Uuid> for AccountId {
    fn from(id: Uuid) -> Self {
        Self(id)
    }
}

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Role {
    Customer,
    Agent,
}

impl Role {
    pub fn as_str(self) -> &'static str {
        match self {
            Self::Customer => "customer",
            Self::Agent => "agent",
        }
    }

    pub fn parse(raw: &str) -> Option<Role> {
        match raw {
            "customer" => Some(Self::Customer),
            "agent" => Some(Self::Agent),
            _ => None,
        }
    }
}

#[derive(Debug)]
pub struct Account {
    pub id: AccountId,
    pub email: Email,
    pub role: Role,
    pub created_at: OffsetDateTime,
}

pub struct NewAccount {
    pub id: AccountId,
    pub email: Email,
    pub password_hash: String,
    pub role: Role,
    pub created_at: OffsetDateTime,
}
