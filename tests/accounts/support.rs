use std::net::SocketAddr;
use std::path::Path;

use base64::Engine;
use base64::engine::general_purpose::URL_SAFE_NO_PAD;
use serde_json::{Value, json};
use sha2::{Digest, Sha256};
use time::format_description::well_known::Rfc3339;
use time::{Duration, OffsetDateTime};
use uuid::Uuid;

use crate::harness::database::Database;
use crate::harness::http::{Response, post_json, request_bytes, send_bytes};

pub const PASSWORD: &str = "customer-password-123";

const SIGN_UP_PATH: &str = "/v1/accounts";
const SIGN_IN_PATH: &str = "/v1/sessions";
const EMAIL_QUERY: &str = "SELECT email FROM accounts WHERE email = ?";
const HASH_QUERY: &str = "SELECT password_hash FROM accounts WHERE email = ?";
const ACCOUNT_COUNT_QUERY: &str = "SELECT COUNT(*) FROM accounts";
const SESSION_COUNT_QUERY: &str = "SELECT COUNT(*) FROM sessions";
const TICKET_COUNT_QUERY: &str = "SELECT COUNT(*) FROM tickets";
const ACCOUNT_ROWS_BY_EMAIL_QUERY: &str =
    "SELECT id, role, password_hash FROM accounts WHERE email = ?";
const ACCOUNT_IDS_BY_ROLE_QUERY: &str = "SELECT id FROM accounts WHERE role = ?";
const SESSION_BY_DIGEST_QUERY: &str =
    "SELECT token_digest, account_id, created_at, expires_at FROM sessions WHERE token_digest = ?";
const SESSION_BY_ACCOUNT_QUERY: &str =
    "SELECT token_digest, account_id, created_at, expires_at FROM sessions WHERE account_id = ?";
const SET_SESSION_EXPIRY_STATEMENT: &str =
    "UPDATE sessions SET expires_at = ? WHERE token_digest = ?";

pub fn sign_up(address: SocketAddr, body: &Value) -> Response {
    post_json(address, SIGN_UP_PATH, body).expect("sign up over HTTP")
}

pub fn sign_up_customer(address: SocketAddr) -> (String, String) {
    let email = format!("member-{}@example.com", Uuid::now_v7().simple());
    let response = sign_up(address, &json!({"email": email, "password": PASSWORD}));
    assert_eq!(response.status(), 201, "sign up of {email}");
    let id = response.json()["id"]
        .as_str()
        .expect("the sign up body has an id")
        .to_owned();
    (email, id)
}

pub fn sign_up_raw(address: SocketAddr, body: &[u8], content_type: &[u8]) -> Response {
    send_bytes(
        address,
        &request_bytes(
            "POST",
            SIGN_UP_PATH,
            &[("Content-Type", content_type)],
            body,
        ),
    )
    .expect("sign up over HTTP")
}

pub fn sign_in(address: SocketAddr, email: &str, password: &str) -> Response {
    let credentials = json!({"email": email, "password": password});
    post_json(address, SIGN_IN_PATH, &credentials).expect("sign in over HTTP")
}

pub fn sorted_keys(value: &Value) -> Vec<&str> {
    let mut keys: Vec<&str> = value
        .as_object()
        .expect("the body is an object")
        .keys()
        .map(String::as_str)
        .collect();
    keys.sort_unstable();
    keys
}

pub async fn account_emails(path: &Path, email: &str) -> Vec<String> {
    let database = Database::open(path).await;
    let emails = database.strings(EMAIL_QUERY, email).await;
    database.close().await;
    emails
}

pub async fn account_hashes(path: &Path, email: &str) -> Vec<String> {
    let database = Database::open(path).await;
    let hashes = database.strings(HASH_QUERY, email).await;
    database.close().await;
    hashes
}

pub async fn account_count(path: &Path) -> i64 {
    let database = Database::open(path).await;
    let count = database.count(ACCOUNT_COUNT_QUERY).await;
    database.close().await;
    count
}

pub fn issued_token(response: &Response) -> String {
    response.json()["token"]
        .as_str()
        .expect("the sign in body has a token")
        .to_owned()
}

pub fn get_with_authorization(address: SocketAddr, path: &str, authorization: &[u8]) -> Response {
    send_bytes(
        address,
        &request_bytes("GET", path, &[("Authorization", authorization)], &[]),
    )
    .expect("get over HTTP")
}

pub fn get_with_token(address: SocketAddr, path: &str, token: &str) -> Response {
    get_with_authorization(address, path, format!("Bearer {token}").as_bytes())
}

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

pub fn one_minute_ago() -> String {
    (OffsetDateTime::now_utc() - Duration::minutes(1))
        .format(&Rfc3339)
        .expect("format the expiry")
}

pub async fn ticket_count(path: &Path) -> i64 {
    let database = Database::open(path).await;
    let count = database.count(TICKET_COUNT_QUERY).await;
    database.close().await;
    count
}

pub fn token_digest(token: &str) -> String {
    URL_SAFE_NO_PAD.encode(Sha256::digest(token.as_bytes()))
}

pub async fn session_rows_for_digest(path: &Path, digest: &str) -> Vec<Vec<String>> {
    let database = Database::open(path).await;
    let rows = database
        .text_rows(SESSION_BY_DIGEST_QUERY, &[digest.to_owned()])
        .await;
    database.close().await;
    rows
}

pub async fn session_rows_for_account(path: &Path, account_id: &str) -> Vec<Vec<String>> {
    let database = Database::open(path).await;
    let rows = database
        .text_rows(SESSION_BY_ACCOUNT_QUERY, &[account_id.to_owned()])
        .await;
    database.close().await;
    rows
}

pub async fn session_count(path: &Path) -> i64 {
    let database = Database::open(path).await;
    let count = database.count(SESSION_COUNT_QUERY).await;
    database.close().await;
    count
}

pub async fn set_session_expiry(path: &Path, digest: &str, expires_at: &str) {
    let database = Database::open(path).await;
    let changed = database
        .execute(
            SET_SESSION_EXPIRY_STATEMENT,
            &[expires_at.to_owned(), digest.to_owned()],
        )
        .await;
    database.close().await;
    assert_eq!(changed, 1, "the session to date is not in the database");
}
