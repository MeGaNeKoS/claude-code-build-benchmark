use std::net::SocketAddr;
use std::path::Path;
use std::sync::Barrier;
use std::thread;

use serde_json::{Value, json};
use uuid::Uuid;

use crate::harness::caller::{PASSWORD, sign_up};
use crate::harness::directory::TestDirectory;
use crate::harness::process::Process;
use crate::harness::values::sorted_keys;
use crate::support::{account_count, account_emails, sign_up_raw};

const REQUEST_INVALID_CODE: &str = "request_invalid";
const INVALID_FIELDS_DETAIL: &str = "The request has invalid fields.";
const EMAIL_TAKEN_CODE: &str = "email_taken";
const JSON_CONTENT_TYPE: &[u8] = b"application/json";
const TEXT_CONTENT_TYPE: &[u8] = b"text/plain";
const TAKEN_EMAIL: &str = "bo@example.com";
const RACE_ROUNDS: usize = 20;
const ONE_AT_MESSAGE: &str = "email must contain exactly one @";
const BEFORE_AT_MESSAGE: &str = "email must have text before the @";
const AFTER_AT_MESSAGE: &str = "email must have text after the @";
const EMAIL_LENGTH_MESSAGE: &str = "email must be at most 254 characters";
const PASSWORD_LENGTH_MESSAGE: &str = "password must be 12 to 128 characters";
const JSON_SYNTAX_DETAIL: &str = "The request body is not valid JSON.";
const JSON_DATA_DETAIL: &str = "The request body lacks a field or has a field of the wrong type.";
const CONTENT_TYPE_DETAIL: &str = "The request content type must be application/json.";

#[tokio::test]
async fn taken_email_is_refused_in_any_letter_case() {
    let directory = TestDirectory::create("accounts-taken-email");
    let mut process = Process::spawn(&directory, &[]);
    process.wait_until_serving();
    let first = sign_up(
        process.address(),
        &json!({"email": TAKEN_EMAIL, "password": PASSWORD}),
    );
    assert_eq!(first.status(), 201, "the first sign up");

    for variant in ["bo@example.com", "BO@EXAMPLE.COM", " Bo@Example.com "] {
        let response = sign_up(
            process.address(),
            &json!({"email": variant, "password": PASSWORD}),
        );
        assert_eq!(response.status(), 409, "{variant:?}: status");
        assert_eq!(
            response.json()["code"],
            json!(EMAIL_TAKEN_CODE),
            "{variant:?}: code"
        );
    }
    assert_eq!(
        account_emails(&directory.database_path(), TAKEN_EMAIL)
            .await
            .len(),
        1,
        "accounts for the taken email"
    );
}

struct InvalidRow {
    name: &'static str,
    body: Value,
    errors: Vec<(&'static str, &'static str)>,
}

#[tokio::test]
async fn invalid_fields_are_refused_one_entry_per_field() {
    let directory = TestDirectory::create("accounts-invalid-fields");
    let mut process = Process::spawn(&directory, &[]);
    process.wait_until_serving();
    let rows = [
        InvalidRow {
            name: "no @",
            body: json!({"email": "bo.example.com", "password": PASSWORD}),
            errors: vec![("email", ONE_AT_MESSAGE)],
        },
        InvalidRow {
            name: "two @",
            body: json!({"email": "a@b@example.com", "password": PASSWORD}),
            errors: vec![("email", ONE_AT_MESSAGE)],
        },
        InvalidRow {
            name: "nothing before @",
            body: json!({"email": "@example.com", "password": PASSWORD}),
            errors: vec![("email", BEFORE_AT_MESSAGE)],
        },
        InvalidRow {
            name: "nothing after @",
            body: json!({"email": "bo@", "password": PASSWORD}),
            errors: vec![("email", AFTER_AT_MESSAGE)],
        },
        InvalidRow {
            name: "255 character email",
            body: json!({"email": format!("{}@example.com", "a".repeat(243)), "password": PASSWORD}),
            errors: vec![("email", EMAIL_LENGTH_MESSAGE)],
        },
        InvalidRow {
            name: "11 character password",
            body: json!({"email": "bo@example.com", "password": "x".repeat(11)}),
            errors: vec![("password", PASSWORD_LENGTH_MESSAGE)],
        },
        InvalidRow {
            name: "129 character password",
            body: json!({"email": "bo@example.com", "password": "x".repeat(129)}),
            errors: vec![("password", PASSWORD_LENGTH_MESSAGE)],
        },
        InvalidRow {
            name: "bad email and bad password",
            body: json!({"email": "bo.example.com", "password": "x".repeat(11)}),
            errors: vec![
                ("email", ONE_AT_MESSAGE),
                ("password", PASSWORD_LENGTH_MESSAGE),
            ],
        },
    ];
    for row in rows {
        assert_invalid_fields_refused(process.address(), &directory.database_path(), &row).await;
    }
}

async fn assert_invalid_fields_refused(address: SocketAddr, database: &Path, row: &InvalidRow) {
    let name = row.name;
    let accounts_before = account_count(database).await;
    let response = sign_up(address, &row.body);
    assert_eq!(response.status(), 400, "{name}: status");
    let body = response.json();
    assert_eq!(body["code"], json!(REQUEST_INVALID_CODE), "{name}: code");
    assert_eq!(
        body["detail"],
        json!(INVALID_FIELDS_DETAIL),
        "{name}: detail"
    );
    let entries: Vec<(&str, &str)> = body["errors"]
        .as_array()
        .expect("errors is an array")
        .iter()
        .map(|entry| {
            (
                entry["field"].as_str().expect("entry field"),
                entry["message"].as_str().expect("entry message"),
            )
        })
        .collect();
    assert_eq!(entries, row.errors, "{name}: errors");
    assert_eq!(
        account_count(database).await,
        accounts_before,
        "{name}: a row was added"
    );
}

struct UnreadableRow {
    name: &'static str,
    body: &'static [u8],
    content_type: &'static [u8],
    detail: &'static str,
    submitted: &'static [&'static str],
}

#[tokio::test]
async fn unreadable_bodies_are_refused() {
    let directory = TestDirectory::create("accounts-unreadable-bodies");
    let mut process = Process::spawn(&directory, &[]);
    process.wait_until_serving();
    let rows = [
        UnreadableRow {
            name: "not JSON",
            body: b"not json",
            content_type: JSON_CONTENT_TYPE,
            detail: JSON_SYNTAX_DETAIL,
            submitted: &["not json"],
        },
        UnreadableRow {
            name: "missing password",
            body: br#"{"email":"a@example.com"}"#,
            content_type: JSON_CONTENT_TYPE,
            detail: JSON_DATA_DETAIL,
            submitted: &["a@example.com"],
        },
        UnreadableRow {
            name: "password of the wrong type",
            body: br#"{"email":"a@example.com","password":123456789012}"#,
            content_type: JSON_CONTENT_TYPE,
            detail: JSON_DATA_DETAIL,
            submitted: &["a@example.com", "123456789012"],
        },
        UnreadableRow {
            name: "text/plain content type",
            body: br#"{"email":"a@example.com","password":"customer-password-123"}"#,
            content_type: TEXT_CONTENT_TYPE,
            detail: CONTENT_TYPE_DETAIL,
            submitted: &["a@example.com", "customer-password-123"],
        },
    ];
    for row in rows {
        assert_unreadable_refused(process.address(), &row);
    }
}

fn assert_unreadable_refused(address: SocketAddr, row: &UnreadableRow) {
    let name = row.name;
    let response = sign_up_raw(address, row.body, row.content_type);
    assert_eq!(response.status(), 400, "{name}: status");
    let body = response.json();
    assert_eq!(body["code"], json!(REQUEST_INVALID_CODE), "{name}: code");
    assert_eq!(body["detail"], json!(row.detail), "{name}: detail");
    assert_eq!(body["errors"], json!([]), "{name}: errors");
    let text = body.to_string();
    for value in row.submitted {
        assert!(
            !text.contains(value),
            "{name}: the response echoes `{value}`: {text}"
        );
    }
    assert_eq!(
        sorted_keys(&body),
        [
            "code",
            "detail",
            "errors",
            "instance",
            "request_id",
            "status",
            "title",
            "type"
        ],
        "{name}: body keys"
    );
}

#[tokio::test]
async fn two_sign_ups_at_once_with_one_email() {
    let directory = TestDirectory::create("accounts-race");
    let mut process = Process::spawn(&directory, &[]);
    process.wait_until_serving();
    for _ in 0..RACE_ROUNDS {
        let email = format!("race-{}@example.com", Uuid::now_v7().simple());
        let statuses = race_one_email(process.address(), &email);
        assert_eq!(
            statuses,
            [201, 409],
            "the two sign ups for {email}: statuses"
        );
        assert_eq!(
            account_emails(&directory.database_path(), &email)
                .await
                .len(),
            1,
            "accounts for {email}"
        );
    }
}

fn race_one_email(address: SocketAddr, email: &str) -> [u16; 2] {
    let body = json!({"email": email, "password": PASSWORD});
    let start = Barrier::new(2);
    let (first, second) = thread::scope(|scope| {
        let first = scope.spawn(|| {
            start.wait();
            sign_up(address, &body)
        });
        let second = scope.spawn(|| {
            start.wait();
            sign_up(address, &body)
        });
        (
            first.join().expect("the first sign up thread"),
            second.join().expect("the second sign up thread"),
        )
    });
    for response in [&first, &second] {
        if response.status() == 409 {
            assert_eq!(response.json()["code"], json!(EMAIL_TAKEN_CODE));
        }
    }
    let mut statuses = [first.status(), second.status()];
    statuses.sort_unstable();
    statuses
}
