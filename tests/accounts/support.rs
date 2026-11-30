use std::net::SocketAddr;
use std::path::Path;

use serde_json::{Value, json};

use crate::harness::database::Database;
use crate::harness::http::{Response, post_json, request_bytes, send_bytes};

pub const PASSWORD: &str = "customer-password-123";

const SIGN_UP_PATH: &str = "/v1/accounts";
const SIGN_IN_PATH: &str = "/v1/sessions";
const EMAIL_QUERY: &str = "SELECT email FROM accounts WHERE email = ?";
const HASH_QUERY: &str = "SELECT password_hash FROM accounts WHERE email = ?";
const ACCOUNT_COUNT_QUERY: &str = "SELECT COUNT(*) FROM accounts";

pub fn sign_up(address: SocketAddr, body: &Value) -> Response {
    post_json(address, SIGN_UP_PATH, body).expect("sign up over HTTP")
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
