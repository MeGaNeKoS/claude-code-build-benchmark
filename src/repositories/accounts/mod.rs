use sqlx::{Row, sqlite::SqliteRow};

use crate::{
    infrastructure::sqlite::SqlitePool,
    pkg::clock::UtcMillis,
    services::accounts::{
        AccountActor, AccountId, AccountRecord, AccountRepository, AccountRole, AccountValueError,
        Email, NewAccount, PasswordHash, RepositoryError, SessionIssue, SessionRecord,
        SessionTokenDigest,
    },
};

pub struct SqliteAccountRepository {
    pool: SqlitePool,
}

impl SqliteAccountRepository {
    pub fn new(pool: SqlitePool) -> Self {
        Self { pool }
    }
}

impl AccountRepository for SqliteAccountRepository {
    fn find_by_email<'a>(
        &'a self,
        email: &'a Email,
    ) -> crate::services::accounts::AccountFuture<'a, Result<Option<AccountRecord>, RepositoryError>>
    {
        Box::pin(async move {
            let row =
                sqlx::query("SELECT id, email, role, password_hash FROM accounts WHERE email = ?")
                    .bind(email.as_str())
                    .fetch_optional(&self.pool)
                    .await
                    .map_err(|_| RepositoryError::Unavailable)?;
            row.map(account_from_row).transpose()
        })
    }

    fn insert_customer(
        &self,
        account: NewAccount,
    ) -> crate::services::accounts::AccountFuture<'_, Result<(), RepositoryError>> {
        Box::pin(async move {
            sqlx::query(
                "INSERT INTO accounts (id, email, role, password_hash, created_at_ms) VALUES (?, ?, 'customer', ?, ?) ON CONFLICT(email) DO NOTHING",
            )
            .bind(account.id.as_uuid().to_string())
            .bind(account.email.as_str())
            .bind(account.password_hash.as_str())
            .bind(account.created_at.as_i64())
            .execute(&self.pool)
            .await
            .map_err(|_| RepositoryError::Unavailable)?;
            Ok(())
        })
    }

    fn find_agent(
        &self,
    ) -> crate::services::accounts::AccountFuture<'_, Result<Option<AccountRecord>, RepositoryError>>
    {
        Box::pin(async move {
            let row = sqlx::query(
                "SELECT id, email, role, password_hash FROM accounts WHERE role = 'agent'",
            )
            .fetch_optional(&self.pool)
            .await
            .map_err(|_| RepositoryError::Unavailable)?;
            row.map(account_from_row).transpose()
        })
    }

    fn insert_agent(
        &self,
        account: NewAccount,
    ) -> crate::services::accounts::AccountFuture<'_, Result<(), RepositoryError>> {
        Box::pin(async move {
            let mut transaction = self
                .pool
                .begin()
                .await
                .map_err(|_| RepositoryError::Unavailable)?;
            let agent_exists = sqlx::query_scalar::<_, bool>(
                "SELECT EXISTS (SELECT 1 FROM accounts WHERE role = 'agent')",
            )
            .fetch_one(&mut *transaction)
            .await
            .map_err(|_| RepositoryError::Unavailable)?;
            if agent_exists {
                transaction
                    .rollback()
                    .await
                    .map_err(|_| RepositoryError::Unavailable)?;
                return Err(RepositoryError::AgentAlreadyExists);
            }
            let email_exists = sqlx::query_scalar::<_, bool>(
                "SELECT EXISTS (SELECT 1 FROM accounts WHERE email = ?)",
            )
            .bind(account.email.as_str())
            .fetch_one(&mut *transaction)
            .await
            .map_err(|_| RepositoryError::Unavailable)?;
            if email_exists {
                transaction
                    .rollback()
                    .await
                    .map_err(|_| RepositoryError::Unavailable)?;
                return Err(RepositoryError::EmailAlreadyUsed);
            }
            sqlx::query(
                "INSERT INTO accounts (id, email, role, password_hash, created_at_ms) VALUES (?, ?, 'agent', ?, ?)",
            )
            .bind(account.id.as_uuid().to_string())
            .bind(account.email.as_str())
            .bind(account.password_hash.as_str())
            .bind(account.created_at.as_i64())
            .execute(&mut *transaction)
            .await
            .map_err(|_| RepositoryError::Unavailable)?;
            transaction
                .commit()
                .await
                .map_err(|_| RepositoryError::Unavailable)
        })
    }

    fn rotate_agent_password(
        &self,
        account_id: AccountId,
        email: Email,
        current_hash: PasswordHash,
        replacement_hash: PasswordHash,
    ) -> crate::services::accounts::AccountFuture<'_, Result<bool, RepositoryError>> {
        Box::pin(async move {
            let mut transaction = self
                .pool
                .begin()
                .await
                .map_err(|_| RepositoryError::Unavailable)?;
            let update = sqlx::query(
                "UPDATE accounts SET password_hash = ? WHERE id = ? AND email = ? AND role = 'agent' AND password_hash = ?",
            )
            .bind(replacement_hash.as_str())
            .bind(account_id.as_uuid().to_string())
            .bind(email.as_str())
            .bind(current_hash.as_str())
            .execute(&mut *transaction)
            .await
            .map_err(|_| RepositoryError::Unavailable)?;
            if update.rows_affected() != 1 {
                transaction
                    .rollback()
                    .await
                    .map_err(|_| RepositoryError::Unavailable)?;
                return Ok(false);
            }
            sqlx::query("DELETE FROM sessions WHERE account_id = ?")
                .bind(account_id.as_uuid().to_string())
                .execute(&mut *transaction)
                .await
                .map_err(|_| RepositoryError::Unavailable)?;
            transaction
                .commit()
                .await
                .map_err(|_| RepositoryError::Unavailable)?;
            Ok(true)
        })
    }

    fn issue_session(
        &self,
        session: SessionIssue,
    ) -> crate::services::accounts::AccountFuture<'_, Result<(), RepositoryError>> {
        Box::pin(async move {
            let mut transaction = self
                .pool
                .begin()
                .await
                .map_err(|_| RepositoryError::Unavailable)?;
            sqlx::query("DELETE FROM sessions WHERE expires_at_ms <= ?")
                .bind(session.issued_at.as_i64())
                .execute(&mut *transaction)
                .await
                .map_err(|_| RepositoryError::Unavailable)?;
            let current_count =
                sqlx::query_scalar::<_, i64>("SELECT COUNT(*) FROM sessions WHERE account_id = ?")
                    .bind(session.account_id.as_uuid().to_string())
                    .fetch_one(&mut *transaction)
                    .await
                    .map_err(|_| RepositoryError::Unavailable)?;
            let excess_count = current_count + 1 - session.maximum_active_sessions;
            if excess_count > 0 {
                let oldest_digests = sqlx::query(
                    "SELECT token_digest FROM sessions WHERE account_id = ? ORDER BY issued_at_ms ASC, rowid ASC LIMIT ?",
                )
                .bind(session.account_id.as_uuid().to_string())
                .bind(excess_count)
                .fetch_all(&mut *transaction)
                .await
                .map_err(|_| RepositoryError::Unavailable)?;
                for row in oldest_digests {
                    let digest: Vec<u8> = row
                        .try_get("token_digest")
                        .map_err(|_| RepositoryError::InvalidData)?;
                    sqlx::query("DELETE FROM sessions WHERE token_digest = ?")
                        .bind(digest)
                        .execute(&mut *transaction)
                        .await
                        .map_err(|_| RepositoryError::Unavailable)?;
                }
            }
            sqlx::query(
                "INSERT INTO sessions (token_digest, account_id, issued_at_ms, expires_at_ms) VALUES (?, ?, ?, ?)",
            )
            .bind(session.digest.as_bytes().as_slice())
            .bind(session.account_id.as_uuid().to_string())
            .bind(session.issued_at.as_i64())
            .bind(session.expires_at.as_i64())
            .execute(&mut *transaction)
            .await
            .map_err(|_| RepositoryError::Unavailable)?;
            transaction
                .commit()
                .await
                .map_err(|_| RepositoryError::Unavailable)
        })
    }

    fn find_session<'a>(
        &'a self,
        digest: &'a SessionTokenDigest,
    ) -> crate::services::accounts::AccountFuture<'a, Result<Option<SessionRecord>, RepositoryError>>
    {
        Box::pin(async move {
            let row = sqlx::query(
                "SELECT accounts.id, accounts.role, sessions.expires_at_ms FROM sessions JOIN accounts ON accounts.id = sessions.account_id WHERE sessions.token_digest = ?",
            )
            .bind(digest.as_bytes().as_slice())
            .fetch_optional(&self.pool)
            .await
            .map_err(|_| RepositoryError::Unavailable)?;
            row.map(session_from_row).transpose()
        })
    }

    fn revoke_session<'a>(
        &'a self,
        digest: &'a SessionTokenDigest,
    ) -> crate::services::accounts::AccountFuture<'a, Result<(), RepositoryError>> {
        Box::pin(async move {
            sqlx::query("DELETE FROM sessions WHERE token_digest = ?")
                .bind(digest.as_bytes().as_slice())
                .execute(&self.pool)
                .await
                .map_err(|_| RepositoryError::Unavailable)?;
            Ok(())
        })
    }
}

fn account_from_row(row: SqliteRow) -> Result<AccountRecord, RepositoryError> {
    let id = row
        .try_get::<String, _>("id")
        .map_err(|_| RepositoryError::InvalidData)?;
    let email = row
        .try_get::<String, _>("email")
        .map_err(|_| RepositoryError::InvalidData)?;
    let role = row
        .try_get::<String, _>("role")
        .map_err(|_| RepositoryError::InvalidData)?;
    let password_hash = row
        .try_get::<String, _>("password_hash")
        .map_err(|_| RepositoryError::InvalidData)?;
    Ok(AccountRecord {
        id: AccountId::parse_stored(&id).map_err(account_value_error)?,
        email: Email::parse_stored(&email).map_err(account_value_error)?,
        role: AccountRole::from_stored(&role).map_err(account_value_error)?,
        password_hash: PasswordHash::from_encoded(password_hash).map_err(account_value_error)?,
    })
}

fn session_from_row(row: SqliteRow) -> Result<SessionRecord, RepositoryError> {
    let id = row
        .try_get::<String, _>("id")
        .map_err(|_| RepositoryError::InvalidData)?;
    let role = row
        .try_get::<String, _>("role")
        .map_err(|_| RepositoryError::InvalidData)?;
    let expires_at = row
        .try_get::<i64, _>("expires_at_ms")
        .map_err(|_| RepositoryError::InvalidData)?;
    Ok(SessionRecord {
        actor: AccountActor {
            id: AccountId::parse_stored(&id).map_err(account_value_error)?,
            role: AccountRole::from_stored(&role).map_err(account_value_error)?,
        },
        expires_at: UtcMillis::from_database(expires_at)
            .map_err(|_| RepositoryError::InvalidData)?,
    })
}

fn account_value_error(_: AccountValueError) -> RepositoryError {
    RepositoryError::InvalidData
}
