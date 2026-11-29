use std::error::Error;
use std::future::Future;
use std::pin::Pin;

use super::account::{Account, NewAccount};

pub type StoreFuture<'a, Output> = Pin<Box<dyn Future<Output = Output> + Send + 'a>>;

pub trait AccountStore: Send + Sync {
    fn insert_account(
        &self,
        account: NewAccount,
    ) -> StoreFuture<'_, Result<Account, AccountStoreError>>;
}

#[derive(Debug, thiserror::Error)]
pub enum AccountStoreError {
    #[error("email already has an account")]
    EmailTaken,
    #[error("account store is unavailable: {0}")]
    Unavailable(#[source] Box<dyn Error + Send + Sync>),
}
