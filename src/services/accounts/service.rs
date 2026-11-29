use std::error::Error;
use std::sync::Arc;
use std::time::Duration;

use tracing::info;

use crate::pkg::clock::Clock;
use crate::pkg::password::{PasswordHashError, PasswordHasher};

use super::account::{Account, AccountId, NewAccount, Role};
use super::actor::Actor;
use super::agent::{self, AgentProvisioning};
use super::email::Email;
use super::password::Password;
use super::session::{IssuedSession, NewSession, SessionToken, SessionTokenError, session_is_live};
use super::sign_in_lockout::{self, FAILURE_WINDOW, SignInFailures};
use super::store::{AccountStore, AccountStoreError, StoredCredentials};

pub struct AccountDependencies {
    pub store: Arc<dyn AccountStore>,
    pub failures: Arc<dyn SignInFailures>,
    pub hasher: PasswordHasher,
    pub clock: Arc<dyn Clock>,
}

pub struct AccountService {
    store: Arc<dyn AccountStore>,
    failures: Arc<dyn SignInFailures>,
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

#[derive(Debug, thiserror::Error)]
pub enum SignInError {
    #[error("email or password is incorrect")]
    InvalidCredentials,
    #[error("too many failed sign ins for this email")]
    Locked { retry_after: Duration },
    #[error("too many sign ins are waiting for a password check")]
    Busy,
    #[error("sign in is unavailable: {0}")]
    Unavailable(#[source] Box<dyn Error + Send + Sync>),
}

#[derive(Debug, thiserror::Error)]
pub enum ProvisionAgentError {
    #[error("the email belongs to a customer account")]
    BelongsToCustomer,
    #[error("agent provisioning is unavailable: {0}")]
    Unavailable(#[source] Box<dyn Error + Send + Sync>),
}

#[derive(Debug, thiserror::Error)]
pub enum AuthenticateError {
    #[error("session token is unknown, malformed, or expired")]
    Invalid,
    #[error("authentication is unavailable: {0}")]
    Unavailable(#[source] Box<dyn Error + Send + Sync>),
}

impl AccountService {
    pub fn new(dependencies: AccountDependencies) -> Self {
        Self {
            store: dependencies.store,
            failures: dependencies.failures,
            hasher: dependencies.hasher,
            clock: dependencies.clock,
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

    pub async fn provision_agent(
        &self,
        email: Email,
        password: Password,
    ) -> Result<(), ProvisionAgentError> {
        let existing = self.store.find_role(&email).await?;
        let provisioning = agent::provisioning_for(existing.as_ref())?;
        let password_hash = self.hasher.hash(password.expose()).await?;
        match provisioning {
            AgentProvisioning::Create => self.create_agent(email, password_hash).await,
            AgentProvisioning::ResetPassword(account_id) => {
                self.reset_agent_password(account_id, &email, password_hash)
                    .await
            }
        }
    }

    async fn create_agent(
        &self,
        email: Email,
        password_hash: String,
    ) -> Result<(), ProvisionAgentError> {
        let account = NewAccount {
            id: AccountId::new_v7(),
            email: email.clone(),
            password_hash,
            role: Role::Agent,
            created_at: self.clock.now(),
        };
        self.store.insert_account(account).await?;
        info!(email = email.as_str(), "agent account created");
        Ok(())
    }

    async fn reset_agent_password(
        &self,
        account_id: AccountId,
        email: &Email,
        password_hash: String,
    ) -> Result<(), ProvisionAgentError> {
        self.store
            .set_password_hash(account_id, password_hash)
            .await?;
        info!(email = email.as_str(), "agent password set from config");
        Ok(())
    }

    pub async fn authenticate(&self, token: &SessionToken) -> Result<Actor, AuthenticateError> {
        let session = self
            .store
            .find_session(&token.digest())
            .await?
            .ok_or(AuthenticateError::Invalid)?;
        if !session_is_live(session.expires_at, self.clock.now()) {
            return Err(AuthenticateError::Invalid);
        }
        Ok(Actor {
            account_id: session.account_id,
            role: session.role,
        })
    }

    pub async fn sign_in(
        &self,
        email: Email,
        password: Password,
    ) -> Result<IssuedSession, SignInError> {
        let now = self.clock.now();
        let recent_failures = self.failures.failures_since(&email, now - FAILURE_WINDOW);
        if let Some(retry_after) = sign_in_lockout::retry_after(&recent_failures, now) {
            return Err(SignInError::Locked { retry_after });
        }
        let credentials = self.store.find_credentials(&email).await?;
        let Some(account_id) = self.check_password(credentials, &password).await? else {
            self.failures.record_failure(&email, now);
            return Err(SignInError::InvalidCredentials);
        };
        let token = SessionToken::generate(&mut rand::rngs::SysRng)?;
        self.store.delete_expired_sessions(account_id, now).await?;
        let session = NewSession::starting(&token, account_id, now);
        let expires_at = session.expires_at;
        self.store.insert_session(session).await?;
        Ok(IssuedSession { token, expires_at })
    }

    async fn check_password(
        &self,
        credentials: Option<StoredCredentials>,
        password: &Password,
    ) -> Result<Option<AccountId>, SignInError> {
        let Some(credentials) = credentials else {
            self.hasher.verify_against_decoy(password.expose()).await?;
            return Ok(None);
        };
        let matched = self
            .hasher
            .verify(password.expose(), &credentials.password_hash)
            .await?;
        Ok(matched.then_some(credentials.account_id))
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

impl From<PasswordHashError> for SignInError {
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

impl From<AccountStoreError> for SignInError {
    fn from(error: AccountStoreError) -> Self {
        match error {
            AccountStoreError::EmailTaken => {
                Self::Unavailable("unexpected email conflict on sign in".into())
            }
            AccountStoreError::Unavailable(cause) => Self::Unavailable(cause),
        }
    }
}

impl From<AccountStoreError> for ProvisionAgentError {
    fn from(error: AccountStoreError) -> Self {
        match error {
            AccountStoreError::EmailTaken => {
                Self::Unavailable("unexpected email conflict while provisioning".into())
            }
            AccountStoreError::Unavailable(cause) => Self::Unavailable(cause),
        }
    }
}

impl From<PasswordHashError> for ProvisionAgentError {
    fn from(error: PasswordHashError) -> Self {
        Self::Unavailable(error.to_string().into())
    }
}

impl From<AccountStoreError> for AuthenticateError {
    fn from(error: AccountStoreError) -> Self {
        match error {
            AccountStoreError::EmailTaken => {
                Self::Unavailable("unexpected email conflict while authenticating".into())
            }
            AccountStoreError::Unavailable(cause) => Self::Unavailable(cause),
        }
    }
}

impl From<SessionTokenError> for SignInError {
    fn from(error: SessionTokenError) -> Self {
        Self::Unavailable(error.to_string().into())
    }
}
