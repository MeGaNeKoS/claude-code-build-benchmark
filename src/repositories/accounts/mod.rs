pub mod sign_in_failures;

use std::error::Error;

use sqlx::SqlitePool;
use time::OffsetDateTime;
use time::format_description::well_known::Rfc3339;
use uuid::Uuid;

use crate::services::accounts::account::{Account, AccountId, NewAccount};
use crate::services::accounts::email::Email;
use crate::services::accounts::session::NewSession;
use crate::services::accounts::store::{
    AccountStore, AccountStoreError, StoreFuture, StoredCredentials,
};

const INSERT_ACCOUNT_SQL: &str =
    "INSERT INTO accounts (id, email, password_hash, role, created_at) VALUES (?, ?, ?, ?, ?)";
const FIND_CREDENTIALS_SQL: &str = "SELECT id, password_hash FROM accounts WHERE email = ?";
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
