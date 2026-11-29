use std::error::Error;
use std::future::Future;
use std::pin::Pin;

use time::OffsetDateTime;

use super::account::{Account, AccountId, NewAccount, Role};
use super::email::Email;
use super::session::NewSession;

pub type StoreFuture<'a, Output> = Pin<Box<dyn Future<Output = Output> + Send + 'a>>;

pub struct StoredCredentials {
    pub account_id: AccountId,
    pub password_hash: String,
}

pub struct StoredRole {
    pub account_id: AccountId,
    pub role: Role,
}

pub struct StoredSession {
    pub account_id: AccountId,
    pub role: Role,
    pub expires_at: OffsetDateTime,
}

pub trait AccountStore: Send + Sync {
    fn insert_account(
        &self,
        account: NewAccount,
    ) -> StoreFuture<'_, Result<Account, AccountStoreError>>;

    fn find_credentials(
        &self,
        email: &Email,
    ) -> StoreFuture<'_, Result<Option<StoredCredentials>, AccountStoreError>>;

    fn find_role(
        &self,
        email: &Email,
    ) -> StoreFuture<'_, Result<Option<StoredRole>, AccountStoreError>>;

    fn find_session(
        &self,
        token_digest: &str,
    ) -> StoreFuture<'_, Result<Option<StoredSession>, AccountStoreError>>;

    fn set_password_hash(
        &self,
        account_id: AccountId,
        password_hash: String,
    ) -> StoreFuture<'_, Result<(), AccountStoreError>>;

    fn delete_expired_sessions(
        &self,
        account_id: AccountId,
        now: OffsetDateTime,
    ) -> StoreFuture<'_, Result<(), AccountStoreError>>;

    fn insert_session(&self, session: NewSession)
    -> StoreFuture<'_, Result<(), AccountStoreError>>;
}

#[derive(Debug, thiserror::Error)]
pub enum AccountStoreError {
    #[error("email already has an account")]
    EmailTaken,
    #[error("account store is unavailable: {0}")]
    Unavailable(#[source] Box<dyn Error + Send + Sync>),
}
