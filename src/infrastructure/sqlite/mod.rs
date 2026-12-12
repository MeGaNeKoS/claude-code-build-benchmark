use std::{
    error::Error,
    fmt::{Display, Formatter},
    path::Path,
    time::Duration,
};

use sqlx::{
    migrate::MigrateError,
    sqlite::{SqliteConnectOptions, SqliteJournalMode, SqlitePoolOptions, SqliteSynchronous},
};

pub type SqlitePool = sqlx::SqlitePool;

const CONNECTION_LIMIT: u32 = 4;
const CONNECTION_ACQUIRE_TIMEOUT: Duration = Duration::from_secs(3);
const SQLITE_BUSY_TIMEOUT: Duration = Duration::from_secs(2);
const MINIMUM_PATCHED_SQLITE_VERSION: (u64, u64, u64) = (3, 51, 3);

#[derive(Debug)]
pub enum SqliteError {
    Pool(sqlx::Error),
    Migration(MigrateError),
    VersionQuery(sqlx::Error),
    UnsupportedVersion(String),
    Probe(sqlx::Error),
}

impl Display for SqliteError {
    fn fmt(&self, formatter: &mut Formatter<'_>) -> std::fmt::Result {
        match self {
            Self::Pool(_) => formatter.write_str("SQLite pool initialization failed"),
            Self::Migration(_) => formatter.write_str("SQLite migration failed"),
            Self::VersionQuery(_) => formatter.write_str("SQLite version query failed"),
            Self::UnsupportedVersion(version) => {
                write!(
                    formatter,
                    "SQLite {version} does not include the WAL reset fix"
                )
            }
            Self::Probe(_) => formatter.write_str("SQLite readiness probe failed"),
        }
    }
}

impl Error for SqliteError {
    fn source(&self) -> Option<&(dyn Error + 'static)> {
        match self {
            Self::Pool(error) | Self::VersionQuery(error) | Self::Probe(error) => Some(error),
            Self::Migration(error) => Some(error),
            Self::UnsupportedVersion(_) => None,
        }
    }
}

pub async fn open_pool(path: &Path) -> Result<SqlitePool, SqliteError> {
    let connect_options = SqliteConnectOptions::new()
        .filename(path)
        .create_if_missing(true)
        .foreign_keys(true)
        .journal_mode(SqliteJournalMode::Wal)
        .synchronous(SqliteSynchronous::Full)
        .busy_timeout(SQLITE_BUSY_TIMEOUT);
    SqlitePoolOptions::new()
        .max_connections(CONNECTION_LIMIT)
        .acquire_timeout(CONNECTION_ACQUIRE_TIMEOUT)
        .connect_with(connect_options)
        .await
        .map_err(SqliteError::Pool)
}

pub async fn migrate(pool: &SqlitePool) -> Result<(), SqliteError> {
    static MIGRATOR: sqlx::migrate::Migrator = sqlx::migrate!("./migrations");
    MIGRATOR.run(pool).await.map_err(SqliteError::Migration)
}

pub async fn verify_runtime_version(pool: &SqlitePool) -> Result<String, SqliteError> {
    let version = sqlx::query_scalar::<_, String>("SELECT sqlite_version()")
        .fetch_one(pool)
        .await
        .map_err(SqliteError::VersionQuery)?;
    if !version_has_wal_reset_fix(&version) {
        return Err(SqliteError::UnsupportedVersion(version));
    }
    Ok(version)
}

pub async fn probe(pool: &SqlitePool) -> Result<(), SqliteError> {
    sqlx::query_scalar::<_, i64>("SELECT 1")
        .fetch_one(pool)
        .await
        .map(|_| ())
        .map_err(SqliteError::Probe)
}

fn version_has_wal_reset_fix(version: &str) -> bool {
    parse_sqlite_version(version)
        .is_some_and(|parsed_version| parsed_version >= MINIMUM_PATCHED_SQLITE_VERSION)
}

fn parse_sqlite_version(version: &str) -> Option<(u64, u64, u64)> {
    let mut components = version.split('.');
    let major = components.next()?.parse().ok()?;
    let minor = components.next()?.parse().ok()?;
    let patch = components.next()?.parse().ok()?;
    if components.next().is_some() {
        return None;
    }
    Some((major, minor, patch))
}
