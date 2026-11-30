use std::path::Path;

use super::database::Database;

const ACCOUNT_ROWS_BY_EMAIL_QUERY: &str =
    "SELECT id, role, password_hash FROM accounts WHERE email = ?";
const ACCOUNT_IDS_BY_ROLE_QUERY: &str = "SELECT id FROM accounts WHERE role = ?";
const TICKET_COUNT_QUERY: &str = "SELECT COUNT(*) FROM tickets";

pub async fn account_rows_by_email(path: &Path, email: &str) -> Vec<Vec<String>> {
    let database = Database::open(path).await;
    let rows = database
        .text_rows(ACCOUNT_ROWS_BY_EMAIL_QUERY, &[email.to_owned()])
        .await;
    database.close().await;
    rows
}

pub async fn account_ids_with_role(path: &Path, role: &str) -> Vec<String> {
    let database = Database::open(path).await;
    let rows = database
        .text_rows(ACCOUNT_IDS_BY_ROLE_QUERY, &[role.to_owned()])
        .await;
    database.close().await;
    rows.into_iter().map(|row| row[0].clone()).collect()
}

pub async fn ticket_count(path: &Path) -> i64 {
    let database = Database::open(path).await;
    let count = database.count(TICKET_COUNT_QUERY).await;
    database.close().await;
    count
}
