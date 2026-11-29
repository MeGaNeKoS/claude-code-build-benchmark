use std::error::Error;
use std::sync::Arc;

use crate::pkg::clock::Clock;
use crate::pkg::password::{PasswordHashError, PasswordHasher};

use super::account::{Account, AccountId, NewAccount, Role};
use super::email::Email;
use super::password::Password;
use super::store::{AccountStore, AccountStoreError};

pub struct AccountService {
    store: Arc<dyn AccountStore>,
    hasher: PasswordHasher,
    clock: Arc<dyn Clock>,
}

#[derive(Debug, thiserror::Error)]
pub enum SignUpError {
    #[error("email already has an account")]
    EmailTaken,
    #[error("too many sign ups are waiting for a password hash")]
    Busy,
    #[error("sign up is unavailable: {0}")]
    Unavailable(#[source] Box<dyn Error + Send + Sync>),
}

impl AccountService {
    pub fn new(
        store: Arc<dyn AccountStore>,
        hasher: PasswordHasher,
        clock: Arc<dyn Clock>,
    ) -> Self {
        Self {
            store,
            hasher,
            clock,
        }
    }

    pub async fn sign_up(&self, email: Email, password: Password) -> Result<Account, SignUpError> {
        let password_hash = self.hasher.hash(password.expose()).await?;
        let account = NewAccount {
            id: AccountId::new_v7(),
            email,
            password_hash,
            role: Role::Customer,
            created_at: self.clock.now(),
        };
        Ok(self.store.insert_account(account).await?)
    }
}

impl From<PasswordHashError> for SignUpError {
    fn from(error: PasswordHashError) -> Self {
        match error {
            PasswordHashError::Busy => Self::Busy,
            PasswordHashError::Failed(message) => Self::Unavailable(message.into()),
        }
    }
}

impl From<AccountStoreError> for SignUpError {
    fn from(error: AccountStoreError) -> Self {
        match error {
            AccountStoreError::EmailTaken => Self::EmailTaken,
            AccountStoreError::Unavailable(cause) => Self::Unavailable(cause),
        }
    }
}
