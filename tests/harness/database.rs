use std::fs;
use std::path::Path;

use sqlx::SqlitePool;
use sqlx::sqlite::{SqliteConnectOptions, SqlitePoolOptions};

const MIGRATIONS_DIRECTORY: &str = concat!(env!("CARGO_MANIFEST_DIR"), "/migrations");
const UP_MIGRATION_SUFFIX: &str = ".up.sql";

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
