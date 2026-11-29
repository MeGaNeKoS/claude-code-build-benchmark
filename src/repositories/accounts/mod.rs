use std::error::Error;

use sqlx::SqlitePool;
use time::format_description::well_known::Rfc3339;

use crate::services::accounts::account::{Account, NewAccount};
use crate::services::accounts::store::{AccountStore, AccountStoreError, StoreFuture};

const INSERT_ACCOUNT_SQL: &str =
    "INSERT INTO accounts (id, email, password_hash, role, created_at) VALUES (?, ?, ?, ?, ?)";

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
