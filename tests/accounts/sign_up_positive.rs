use std::net::SocketAddr;
use std::path::Path;

use serde_json::{Value, json};
use time::format_description::well_known::Rfc3339;
use time::{OffsetDateTime, UtcOffset};
use uuid::Uuid;

use crate::harness::caller::{PASSWORD, sign_in, sign_up};
use crate::harness::directory::TestDirectory;
use crate::harness::process::Process;
use crate::harness::values::sorted_keys;
use crate::support::{account_emails, account_hashes};

const ACCOUNT_KEYS: [&str; 4] = ["created_at", "email", "id", "role"];
const ARGON2ID_PREFIX: &str = "$argon2id$";
const EXACT_PASSWORD_CHARS: usize = 12;
const LONGEST_EMAIL_LOCAL_CHARS: usize = 242;

fn unique_email() -> String {
    format!("customer-{}@example.com", Uuid::now_v7().simple())
}

#[tokio::test]
async fn sign_up_creates_a_customer() {
    let directory = TestDirectory::create("accounts-sign-up-creates");
    let mut process = Process::spawn(&directory, &[]);
    process.wait_until_serving();
    let rows = [
        (
            "plain body with a 12 character password",
            json!({"email": unique_email(), "password": "x".repeat(EXACT_PASSWORD_CHARS)}),
        ),
        (
            "128 character password",
            json!({"email": unique_email(), "password": "Aa1!".repeat(32)}),
        ),
        (
            "254 character email",
            json!({"email": longest_email(), "password": PASSWORD}),
        ),
        (
            "body with role agent",
            json!({"email": unique_email(), "password": PASSWORD, "role": "agent"}),
        ),
    ];
    for (name, body) in rows {
        assert_customer_created(process.address(), &directory.database_path(), name, &body).await;
    }
}

fn longest_email() -> String {
    format!("{}@example.com", "a".repeat(LONGEST_EMAIL_LOCAL_CHARS))
}

async fn assert_customer_created(address: SocketAddr, database: &Path, name: &str, body: &Value) {
    let email = body["email"].as_str().expect("the row has an email");
    let password = body["password"].as_str().expect("the row has a password");
    let response = sign_up(address, body);
    assert_eq!(response.status(), 201, "{name}: status");

    let created = response.json();
    assert_eq!(sorted_keys(&created), ACCOUNT_KEYS, "{name}: body keys");
    assert_eq!(created["email"], json!(email), "{name}: email");
    assert_eq!(created["role"], json!("customer"), "{name}: role");
    assert_utc_rfc3339(created["created_at"].as_str(), name);

    let hashes = account_hashes(database, email).await;
    assert_eq!(hashes.len(), 1, "{name}: one stored account for the email");
    assert!(
        hashes[0].starts_with(ARGON2ID_PREFIX),
        "{name}: the stored hash is not argon2id"
    );
    assert!(
        !hashes[0].contains(password),
        "{name}: the stored hash contains the password"
    );

    assert_eq!(
        sign_in(address, email, password).status(),
        201,
        "{name}: sign in with the sign up credentials"
    );
}

fn assert_utc_rfc3339(text: Option<&str>, name: &str) {
    let text = text.unwrap_or_else(|| panic!("{name}: created_at is not a string"));
    let parsed = OffsetDateTime::parse(text, &Rfc3339)
        .unwrap_or_else(|error| panic!("{name}: created_at `{text}` is not RFC 3339: {error}"));
    assert_eq!(
        parsed.offset(),
        UtcOffset::UTC,
        "{name}: created_at is not UTC"
    );
}

#[tokio::test]
async fn email_is_stored_trimmed_and_lowercased() {
    let directory = TestDirectory::create("accounts-email-normalized");
    let mut process = Process::spawn(&directory, &[]);
    process.wait_until_serving();

    let response = sign_up(
        process.address(),
        &json!({"email": " Ann@Example.COM ", "password": PASSWORD}),
    );
    assert_eq!(response.status(), 201);
    assert_eq!(response.json()["email"], json!("ann@example.com"));
    assert_eq!(
        account_emails(&directory.database_path(), "ann@example.com").await,
        vec!["ann@example.com".to_owned()],
        "the stored email"
    );
    assert_eq!(
        sign_in(process.address(), "ANN@example.com", PASSWORD).status(),
        201,
        "sign in with the upper case email"
    );
}
