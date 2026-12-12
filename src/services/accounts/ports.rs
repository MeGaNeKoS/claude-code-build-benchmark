use std::{future::Future, pin::Pin};

use super::model::{
    AccountId, AccountRecord, BearerToken, CredentialError, Email, NewAccount, Password,
    PasswordHash, RepositoryError, SessionIssue, SessionRecord, SessionTokenDigest,
};

pub type AccountFuture<'a, T> = Pin<Box<dyn Future<Output = T> + Send + 'a>>;

pub trait CredentialPort: Send + Sync {
    fn hash_password(
        &self,
        password: Password,
    ) -> AccountFuture<'_, Result<PasswordHash, CredentialError>>;

    fn verify_password(
        &self,
        password: Password,
        password_hash: PasswordHash,
    ) -> AccountFuture<'_, Result<bool, CredentialError>>;

    fn dummy_password_hash(&self) -> Result<PasswordHash, CredentialError>;

    fn new_session_token(&self) -> Result<(BearerToken, SessionTokenDigest), CredentialError>;

    fn digest_presented_token(&self, token: &str) -> Result<SessionTokenDigest, CredentialError>;
}

pub trait AccountRepository: Send + Sync {
    fn find_by_email<'a>(
        &'a self,
        email: &'a Email,
    ) -> AccountFuture<'a, Result<Option<AccountRecord>, RepositoryError>>;

    fn insert_customer(
        &self,
        account: NewAccount,
    ) -> AccountFuture<'_, Result<(), RepositoryError>>;

    fn find_agent(&self) -> AccountFuture<'_, Result<Option<AccountRecord>, RepositoryError>>;

    fn insert_agent(&self, account: NewAccount) -> AccountFuture<'_, Result<(), RepositoryError>>;

    fn rotate_agent_password(
        &self,
        account_id: AccountId,
        email: Email,
        current_hash: PasswordHash,
        replacement_hash: PasswordHash,
    ) -> AccountFuture<'_, Result<bool, RepositoryError>>;

    fn issue_session(
        &self,
        session: SessionIssue,
    ) -> AccountFuture<'_, Result<(), RepositoryError>>;

    fn find_session<'a>(
        &'a self,
        digest: &'a SessionTokenDigest,
    ) -> AccountFuture<'a, Result<Option<SessionRecord>, RepositoryError>>;

    fn revoke_session<'a>(
        &'a self,
        digest: &'a SessionTokenDigest,
    ) -> AccountFuture<'a, Result<(), RepositoryError>>;
}
