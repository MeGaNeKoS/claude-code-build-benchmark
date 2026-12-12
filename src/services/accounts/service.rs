use std::{
    error::Error,
    fmt::{Display, Formatter},
    sync::Arc,
};

use crate::pkg::clock::Clock;

use super::{
    AccountId, AccountRecord, AccountRole, AuthenticatedSession, CredentialError, CredentialPort,
    Email, NewAccount, Password, RepositoryError, SessionGrant, SessionIssue, SessionTokenDigest,
};

const SESSION_LIFETIME_MILLISECONDS: i64 = 24 * 60 * 60 * 1000;
const MAXIMUM_ACTIVE_SESSIONS: i64 = 10;

#[derive(Clone)]
pub struct AccountsService {
    repository: Arc<dyn super::AccountRepository>,
    credentials: Arc<dyn CredentialPort>,
    clock: Arc<dyn Clock>,
}

impl AccountsService {
    pub fn new(
        repository: Arc<dyn super::AccountRepository>,
        credentials: Arc<dyn CredentialPort>,
        clock: Arc<dyn Clock>,
    ) -> Self {
        Self {
            repository,
            credentials,
            clock,
        }
    }

    pub async fn sign_up(
        &self,
        email: Email,
        password: Password,
    ) -> Result<(), AccountServiceError> {
        let password_hash = self
            .credentials
            .hash_password(password)
            .await
            .map_err(map_credential_error)?;
        let account = NewAccount::customer(
            AccountId::new(),
            email,
            password_hash,
            self.clock
                .now()
                .map_err(|_| AccountServiceError::ClockUnavailable)?,
        );
        self.repository
            .insert_customer(account)
            .await
            .map_err(map_repository_error)
    }

    pub async fn sign_in(
        &self,
        email: Email,
        password: Password,
    ) -> Result<SessionGrant, AccountServiceError> {
        let account = self
            .repository
            .find_by_email(&email)
            .await
            .map_err(map_repository_error)?;
        let password_hash = match account.as_ref() {
            Some(account) => account.password_hash.clone(),
            None => self
                .credentials
                .dummy_password_hash()
                .map_err(map_credential_error)?,
        };
        let password_matches = self
            .credentials
            .verify_password(password, password_hash)
            .await
            .map_err(map_credential_error)?;
        let Some(account) = account else {
            return Err(AccountServiceError::InvalidCredentials);
        };
        if !password_matches {
            return Err(AccountServiceError::InvalidCredentials);
        }
        let issued_at = self
            .clock
            .now()
            .map_err(|_| AccountServiceError::ClockUnavailable)?;
        let expires_at = issued_at
            .checked_add(SESSION_LIFETIME_MILLISECONDS)
            .map_err(|_| AccountServiceError::ClockUnavailable)?;
        let (token, digest) = self
            .credentials
            .new_session_token()
            .map_err(map_credential_error)?;
        self.repository
            .issue_session(SessionIssue {
                digest,
                account_id: account.id,
                issued_at,
                expires_at,
                maximum_active_sessions: MAXIMUM_ACTIVE_SESSIONS,
            })
            .await
            .map_err(map_repository_error)?;
        Ok(SessionGrant { token, expires_at })
    }

    pub async fn authenticate(
        &self,
        presented_token: &str,
    ) -> Result<AuthenticatedSession, AccountServiceError> {
        let digest = self
            .credentials
            .digest_presented_token(presented_token)
            .map_err(map_credential_error)?;
        let session = self
            .repository
            .find_session(&digest)
            .await
            .map_err(map_repository_error)?
            .ok_or(AccountServiceError::AuthorizationInvalid)?;
        let now = self
            .clock
            .now()
            .map_err(|_| AccountServiceError::ClockUnavailable)?;
        if session.expires_at <= now {
            return Err(AccountServiceError::AuthorizationInvalid);
        }
        Ok(AuthenticatedSession {
            actor: session.actor,
            digest,
        })
    }

    pub async fn sign_out(&self, digest: &SessionTokenDigest) -> Result<(), AccountServiceError> {
        self.repository
            .revoke_session(digest)
            .await
            .map_err(map_repository_error)
    }

    pub async fn reconcile_agent(
        &self,
        configured_email: String,
        configured_password: String,
    ) -> Result<AccountId, AccountServiceError> {
        let email = Email::parse(&configured_email)
            .map_err(|_| AccountServiceError::InvalidAgentConfiguration)?;
        let password = Password::parse(configured_password)
            .map_err(|_| AccountServiceError::InvalidAgentConfiguration)?;
        if let Some(agent) = self
            .repository
            .find_agent()
            .await
            .map_err(map_repository_error)?
        {
            return self.reconcile_existing_agent(agent, email, password).await;
        }
        self.create_agent(email, password).await
    }

    async fn reconcile_existing_agent(
        &self,
        agent: AccountRecord,
        configured_email: Email,
        configured_password: Password,
    ) -> Result<AccountId, AccountServiceError> {
        if agent.role != AccountRole::Agent {
            return Err(AccountServiceError::StoredDataInvalid);
        }
        if agent.email != configured_email {
            return Err(AccountServiceError::AgentEmailChanged);
        }
        let credentials_match = self
            .credentials
            .verify_password(
                configured_password.duplicate_for_reconciliation(),
                agent.password_hash.clone(),
            )
            .await
            .map_err(map_credential_error)?;
        if credentials_match {
            return Ok(agent.id);
        }
        let replacement_hash = self
            .credentials
            .hash_password(configured_password)
            .await
            .map_err(map_credential_error)?;
        let password_rotated = self
            .repository
            .rotate_agent_password(agent.id, agent.email, agent.password_hash, replacement_hash)
            .await
            .map_err(map_repository_error)?;
        if !password_rotated {
            return Err(AccountServiceError::AgentChangedDuringReconciliation);
        }
        Ok(agent.id)
    }

    async fn create_agent(
        &self,
        email: Email,
        password: Password,
    ) -> Result<AccountId, AccountServiceError> {
        if self
            .repository
            .find_by_email(&email)
            .await
            .map_err(map_repository_error)?
            .is_some()
        {
            return Err(AccountServiceError::AgentEmailCollision);
        }
        let password_hash = self
            .credentials
            .hash_password(password)
            .await
            .map_err(map_credential_error)?;
        let account_id = AccountId::new();
        let account = NewAccount::agent(
            account_id,
            email,
            password_hash,
            self.clock
                .now()
                .map_err(|_| AccountServiceError::ClockUnavailable)?,
        );
        self.repository
            .insert_agent(account)
            .await
            .map_err(map_repository_error)?;
        Ok(account_id)
    }
}

fn map_credential_error(error: CredentialError) -> AccountServiceError {
    match error {
        CredentialError::Busy => AccountServiceError::PasswordCapacity,
        CredentialError::MalformedToken => AccountServiceError::AuthorizationInvalid,
        CredentialError::RandomSourceFailed
        | CredentialError::PasswordHashFailed
        | CredentialError::InvalidStoredPasswordHash
        | CredentialError::WorkerFailed
        | CredentialError::DummyHashUnavailable => AccountServiceError::CredentialsUnavailable,
    }
}

fn map_repository_error(error: RepositoryError) -> AccountServiceError {
    match error {
        RepositoryError::Unavailable => AccountServiceError::StorageUnavailable,
        RepositoryError::InvalidData => AccountServiceError::StoredDataInvalid,
        RepositoryError::EmailAlreadyUsed => AccountServiceError::AgentEmailCollision,
        RepositoryError::AgentAlreadyExists => {
            AccountServiceError::AgentChangedDuringReconciliation
        }
    }
}

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub enum AccountServiceError {
    InvalidCredentials,
    AuthorizationInvalid,
    PasswordCapacity,
    CredentialsUnavailable,
    StorageUnavailable,
    StoredDataInvalid,
    ClockUnavailable,
    InvalidAgentConfiguration,
    AgentEmailChanged,
    AgentEmailCollision,
    AgentChangedDuringReconciliation,
}

impl Display for AccountServiceError {
    fn fmt(&self, formatter: &mut Formatter<'_>) -> std::fmt::Result {
        formatter.write_str(match self {
            Self::InvalidCredentials => "email or password is invalid",
            Self::AuthorizationInvalid => "bearer authorization is invalid",
            Self::PasswordCapacity => "password operation capacity is full",
            Self::CredentialsUnavailable => "credential operation failed",
            Self::StorageUnavailable => "account storage is unavailable",
            Self::StoredDataInvalid => "stored account data is invalid",
            Self::ClockUnavailable => "system clock is unavailable",
            Self::InvalidAgentConfiguration => "configured agent credentials are invalid",
            Self::AgentEmailChanged => "configured agent email does not match the stored agent",
            Self::AgentEmailCollision => "configured agent email belongs to a customer account",
            Self::AgentChangedDuringReconciliation => "agent account changed during startup",
        })
    }
}

impl Error for AccountServiceError {}
