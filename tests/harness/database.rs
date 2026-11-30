use std::fs;
use std::path::Path;

use sqlx::sqlite::{SqliteConnectOptions, SqlitePoolOptions};
use sqlx::{Row, SqlitePool};
use time::{Duration, OffsetDateTime};

use super::values::rfc3339;

const MIGRATIONS_DIRECTORY: &str = concat!(env!("CARGO_MANIFEST_DIR"), "/migrations");
const UP_MIGRATION_SUFFIX: &str = ".up.sql";
const CREATED_BEFORE_RESOLUTION: Duration = Duration::hours(1);

pub struct Database {
    pool: SqlitePool,
}

impl Database {
    pub async fn open(path: &Path) -> Self {
        let options = SqliteConnectOptions::new().filename(path);
        let pool = SqlitePoolOptions::new()
            .max_connections(1)
            .connect_with(options)
            .await
            .expect("open the service database");
        Self { pool }
    }

    pub async fn count(&self, sql: &str) -> i64 {
        sqlx::query_scalar::<_, i64>(sql)
            .fetch_one(&self.pool)
            .await
            .expect("run the count query")
    }

    pub async fn strings(&self, sql: &str, bound: &str) -> Vec<String> {
        sqlx::query_scalar::<_, String>(sql)
            .bind(bound)
            .fetch_all(&self.pool)
            .await
            .expect("run the text query")
    }

    pub async fn text_rows(&self, sql: &str, bounds: &[String]) -> Vec<Vec<String>> {
        let mut query = sqlx::query(sql);
        for bound in bounds {
            query = query.bind(bound.clone());
        }
        query
            .fetch_all(&self.pool)
            .await
            .expect("run the rows query")
            .iter()
            .map(|row| {
                (0..row.len())
                    .map(|index| row.get::<String, _>(index))
                    .collect()
            })
            .collect()
    }

    pub async fn execute(&self, sql: &str, bounds: &[String]) -> u64 {
        let mut query = sqlx::query(sql);
        for bound in bounds {
            query = query.bind(bound.clone());
        }
        query
            .execute(&self.pool)
            .await
            .expect("run the statement")
            .rows_affected()
    }

    pub async fn date_resolved_ticket(&self, ticket_id: &str, resolved_at: OffsetDateTime) {
        let resolved_text = rfc3339(resolved_at);
        let created_text = rfc3339(resolved_at - CREATED_BEFORE_RESOLUTION);
        let rows = self
            .execute(
                "UPDATE tickets SET resolved_at = ?, updated_at = ?, created_at = ? \
                 WHERE id = ? AND status = 'resolved'",
                &[
                    resolved_text.clone(),
                    resolved_text,
                    created_text,
                    ticket_id.to_owned(),
                ],
            )
            .await;
        assert_eq!(rows, 1, "the resolved ticket {ticket_id} is dated");
    }

    pub async fn close(self) {
        self.pool.close().await;
    }
}

pub fn up_migration_count() -> usize {
    fs::read_dir(MIGRATIONS_DIRECTORY)
        .expect("read the migrations directory")
        .map(|entry| {
            entry
                .expect("read a migrations directory entry")
                .file_name()
        })
        .filter(|name| name.to_string_lossy().ends_with(UP_MIGRATION_SUFFIX))
        .count()
}
