use serde_json::json;

use crate::harness::directory::TestDirectory;
use crate::harness::http::{Response, request_bytes, send_bytes};
use crate::harness::process::Process;
use crate::support::{
    PASSWORD, get_with_authorization, issued_token, one_minute_ago, set_session_expiry, sign_in,
    sign_up_customer, ticket_count, token_digest,
};

const TICKETS_PATH: &str = "/v1/tickets";
const NEVER_ISSUED_TOKEN: &str = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA";
const MISSING_HEADER_CODE: &str = "authorization_required";
const MISSING_HEADER_DETAIL: &str =
    "Send the session token in an Authorization header as a Bearer token.";
const INVALID_CODE: &str = "authorization_invalid";
const INVALID_DETAIL: &str = "The session token is malformed, unknown, or expired.";
const BEARER_CHALLENGE: &str = "Bearer";

fn assert_refused(response: &Response, label: &str, code: &str, detail: &str) {
    assert_eq!(response.status(), 401, "{label} status");
    assert_eq!(
        response.header("www-authenticate"),
        Some(BEARER_CHALLENGE),
        "{label} challenge"
    );
    let body = response.json();
    assert_eq!(body["code"], json!(code), "{label} code");
    assert_eq!(body["detail"], json!(detail), "{label} detail");
}

#[tokio::test]
async fn a_missing_header_asks_for_a_token() {
    let directory = TestDirectory::create("accounts-authentication-missing");
    let mut process = Process::spawn(&directory, &[]);
    process.wait_until_serving();
    let database = directory.database_path();

    let get = send_bytes(
        process.address(),
        &request_bytes("GET", TICKETS_PATH, &[], &[]),
    )
    .expect("get over HTTP");
    assert_refused(&get, "GET", MISSING_HEADER_CODE, MISSING_HEADER_DETAIL);

    let tickets_before = ticket_count(&database).await;
    let body =
        json!({"title": "Printer offline", "description": "The office printer does not respond."});
    let post = send_bytes(
        process.address(),
        &request_bytes(
            "POST",
            TICKETS_PATH,
            &[("Content-Type", b"application/json")],
            body.to_string().as_bytes(),
        ),
    )
    .expect("post over HTTP");
    assert_refused(&post, "POST", MISSING_HEADER_CODE, MISSING_HEADER_DETAIL);
    assert_eq!(
        ticket_count(&database).await,
        tickets_before,
        "a refused POST added a ticket"
    );
}

#[tokio::test]
async fn a_bad_token_is_refused() {
    let directory = TestDirectory::create("accounts-authentication-bad");
    let mut process = Process::spawn(&directory, &[]);
    process.wait_until_serving();
    let (email, _) = sign_up_customer(process.address());
    let expired_token = issued_token(&sign_in(process.address(), &email, PASSWORD));
    set_session_expiry(
        &directory.database_path(),
        &token_digest(&expired_token),
        &one_minute_ago(),
    )
    .await;

    let rows = [
        ("Basic scheme", b"Basic abc".to_vec()),
        ("Bearer with no token", b"Bearer".to_vec()),
        (
            "Bearer with an unknown short token",
            b"Bearer not-a-token".to_vec(),
        ),
        (
            "Bearer with 43 characters never issued",
            format!("Bearer {NEVER_ISSUED_TOKEN}").into_bytes(),
        ),
        (
            "Bearer with an expired session",
            format!("Bearer {expired_token}").into_bytes(),
        ),
    ];
    for (label, authorization) in rows {
        let response = get_with_authorization(process.address(), TICKETS_PATH, &authorization);
        assert_refused(&response, label, INVALID_CODE, INVALID_DETAIL);
    }
}
