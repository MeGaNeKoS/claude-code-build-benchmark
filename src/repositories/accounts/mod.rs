pub mod sign_in_failures;

use std::error::Error;

use sqlx::SqlitePool;
use time::OffsetDateTime;
use time::format_description::well_known::Rfc3339;
use uuid::Uuid;

use crate::services::accounts::account::{Account, AccountId, NewAccount, Role};
use crate::services::accounts::email::Email;
use crate::services::accounts::session::NewSession;
use crate::services::accounts::store::{
    AccountStore, AccountStoreError, StoreFuture, StoredCredentials, StoredRole, StoredSession,
};

const INSERT_ACCOUNT_SQL: &str =
    "INSERT INTO accounts (id, email, password_hash, role, created_at) VALUES (?, ?, ?, ?, ?)";
const FIND_CREDENTIALS_SQL: &str = "SELECT id, password_hash FROM accounts WHERE email = ?";
const FIND_ROLE_SQL: &str = "SELECT id, role FROM accounts WHERE email = ?";
const FIND_SESSION_SQL: &str = "SELECT sessions.account_id, accounts.role, sessions.expires_at \
     FROM sessions JOIN accounts ON accounts.id = sessions.account_id \
     WHERE sessions.token_digest = ?";
const SET_PASSWORD_HASH_SQL: &str = "UPDATE accounts SET password_hash = ? WHERE id = ?";
const DELETE_EXPIRED_SESSIONS_SQL: &str =
    "DELETE FROM sessions WHERE account_id = ? AND julianday(expires_at) <= julianday(?)";
const INSERT_SESSION_SQL: &str =
    "INSERT INTO sessions (token_digest, account_id, created_at, expires_at) VALUES (?, ?, ?, ?)";

pub struct SqliteAccountStore {
    pool: SqlitePool,
}

impl SqliteAccountStore {
    pub fn new(pool: SqlitePool) -> Self {
        Self { pool }
    }
}

impl AccountStore for SqliteAccountStore {
    fn insert_account(
        &self,
        account: NewAccount,
    ) -> StoreFuture<'_, Result<Account, AccountStoreError>> {
        Box::pin(async move {
            let created_at = account.created_at.format(&Rfc3339).map_err(unavailable)?;
            sqlx::query(INSERT_ACCOUNT_SQL)
                .bind(account.id.as_uuid().to_string())
                .bind(account.email.as_str())
                .bind(&account.password_hash)
                .bind(account.role.as_str())
                .bind(created_at)
                .execute(&self.pool)
                .await
                .map_err(classify_insert_error)?;
            Ok(Account {
                id: account.id,
                email: account.email,
                role: account.role,
                created_at: account.created_at,
            })
        })
    }

    fn find_credentials(
        &self,
        email: &Email,
    ) -> StoreFuture<'_, Result<Option<StoredCredentials>, AccountStoreError>> {
        let email = email.as_str().to_owned();
        Box::pin(async move {
            let row: Option<(String, String)> = sqlx::query_as(FIND_CREDENTIALS_SQL)
                .bind(email)
                .fetch_optional(&self.pool)
                .await
                .map_err(unavailable)?;
            row.map(|(id, password_hash)| {
                let account_id = Uuid::parse_str(&id).map_err(unavailable)?;
                Ok(StoredCredentials {
                    account_id: AccountId::from(account_id),
                    password_hash,
                })
            })
            .transpose()
        })
    }

    fn find_role(
        &self,
        email: &Email,
    ) -> StoreFuture<'_, Result<Option<StoredRole>, AccountStoreError>> {
        let email = email.as_str().to_owned();
        Box::pin(async move {
            let row: Option<(String, String)> = sqlx::query_as(FIND_ROLE_SQL)
                .bind(email)
                .fetch_optional(&self.pool)
                .await
                .map_err(unavailable)?;
            row.map(|(id, raw_role)| {
                let account_id = Uuid::parse_str(&id).map_err(unavailable)?;
                Ok(StoredRole {
                    account_id: AccountId::from(account_id),
                    role: decode_role(raw_role)?,
                })
            })
            .transpose()
        })
    }

    fn find_session(
        &self,
        token_digest: &str,
    ) -> StoreFuture<'_, Result<Option<StoredSession>, AccountStoreError>> {
        let token_digest = token_digest.to_owned();
        Box::pin(async move {
            let row: Option<(String, String, String)> = sqlx::query_as(FIND_SESSION_SQL)
                .bind(token_digest)
                .fetch_optional(&self.pool)
                .await
                .map_err(unavailable)?;
            row.map(|(id, raw_role, raw_expires_at)| {
                let account_id = Uuid::parse_str(&id).map_err(unavailable)?;
                Ok(StoredSession {
                    account_id: AccountId::from(account_id),
                    role: decode_role(raw_role)?,
                    expires_at: OffsetDateTime::parse(&raw_expires_at, &Rfc3339)
                        .map_err(unavailable)?,
                })
            })
            .transpose()
        })
    }

    fn set_password_hash(
        &self,
        account_id: AccountId,
        password_hash: String,
    ) -> StoreFuture<'_, Result<(), AccountStoreError>> {
        Box::pin(async move {
            let result = sqlx::query(SET_PASSWORD_HASH_SQL)
                .bind(password_hash)
                .bind(account_id.as_uuid().to_string())
                .execute(&self.pool)
                .await
                .map_err(unavailable)?;
            if result.rows_affected() == 0 {
                return Err(unavailable(MissingAccountRow));
            }
            Ok(())
        })
    }

    fn delete_expired_sessions(
        &self,
        account_id: AccountId,
        now: OffsetDateTime,
    ) -> StoreFuture<'_, Result<(), AccountStoreError>> {
        Box::pin(async move {
            let now = now.format(&Rfc3339).map_err(unavailable)?;
            sqlx::query(DELETE_EXPIRED_SESSIONS_SQL)
                .bind(account_id.as_uuid().to_string())
                .bind(now)
                .execute(&self.pool)
                .await
                .map_err(unavailable)?;
            Ok(())
        })
    }

    fn insert_session(
        &self,
        session: NewSession,
    ) -> StoreFuture<'_, Result<(), AccountStoreError>> {
        Box::pin(async move {
            let created_at = session.created_at.format(&Rfc3339).map_err(unavailable)?;
            let expires_at = session.expires_at.format(&Rfc3339).map_err(unavailable)?;
            sqlx::query(INSERT_SESSION_SQL)
                .bind(session.token_digest)
                .bind(session.account_id.as_uuid().to_string())
                .bind(created_at)
                .bind(expires_at)
                .execute(&self.pool)
                .await
                .map_err(unavailable)?;
            Ok(())
        })
    }
}

fn classify_insert_error(failure: sqlx::Error) -> AccountStoreError {
    if matches!(&failure, sqlx::Error::Database(database) if database.is_unique_violation()) {
        return AccountStoreError::EmailTaken;
    }
    unavailable(failure)
}

fn unavailable(cause: impl Error + Send + Sync + 'static) -> AccountStoreError {
    AccountStoreError::Unavailable(Box::new(cause))
}

fn decode_role(raw_role: String) -> Result<Role, AccountStoreError> {
    Role::parse(&raw_role).ok_or_else(|| unavailable(UnknownRole(raw_role)))
}

#[derive(Debug, thiserror::Error)]
#[error("stored account role `{0}` is not a known role")]
struct UnknownRole(String);

#[derive(Debug, thiserror::Error)]
#[error("no account row matched the password update")]
struct MissingAccountRow;
