use base64::Engine;
use base64::engine::general_purpose::URL_SAFE_NO_PAD;
use serde_json::json;
use time::format_description::well_known::Rfc3339;
use time::{Duration, OffsetDateTime, UtcOffset};

use crate::harness::directory::TestDirectory;
use crate::harness::http::Response;
use crate::harness::process::Process;
use crate::support::{
    PASSWORD, get_with_token, session_rows_for_account, session_rows_for_digest, set_session_expiry,
    sign_in, sign_up_customer, sorted_keys, token_digest,
};

const TOKEN_CHARS: usize = 43;
const TOKEN_BYTES: usize = 32;
const SESSION_LIFETIME: Duration = Duration::hours(24);
const CLOCK_TOLERANCE: Duration = Duration::seconds(60);
const DIGEST: usize = 0;
const CREATED: usize = 2;
const EXPIRES: usize = 3;

fn issued_token(response: &Response) -> String {
    response.json()["token"]
        .as_str()
        .expect("the sign in body has a token")
        .to_owned()
}

fn parse_utc(text: &str) -> OffsetDateTime {
    let parsed = OffsetDateTime::parse(text, &Rfc3339)
        .unwrap_or_else(|error| panic!("`{text}` is not RFC 3339: {error}"));
    assert_eq!(parsed.offset(), UtcOffset::UTC, "`{text}` is not UTC");
    parsed
}

#[tokio::test]
async fn sign_in_issues_a_24_hour_token() {
    let directory = TestDirectory::create("accounts-sign-in-token");
    let mut process = Process::spawn(&directory, &[]);
    process.wait_until_serving();
    let (email, _) = sign_up_customer(process.address());

    let response = sign_in(process.address(), &email, PASSWORD);
    assert_eq!(response.status(), 201, "sign in");
    let body = response.json();
    assert_eq!(sorted_keys(&body), ["expires_at", "token"], "body keys");
    let token = issued_token(&response);
    assert_eq!(token.len(), TOKEN_CHARS, "token length");
    let decoded = URL_SAFE_NO_PAD
        .decode(&token)
        .expect("the token is base64url without padding");
    assert_eq!(decoded.len(), TOKEN_BYTES, "token bytes");

    let rows = session_rows_for_digest(&directory.database_path(), &token_digest(&token)).await;
    assert_eq!(rows.len(), 1, "sessions row for the issued token");
    let created = parse_utc(&rows[0][CREATED]);
    let expires = parse_utc(&rows[0][EXPIRES]);
    assert_eq!(expires, created + SESSION_LIFETIME, "stored lifetime");
    assert_eq!(
        parse_utc(body["expires_at"].as_str().expect("expires_at is a string")),
        expires,
        "expires_at in the body"
    );
    let skew = OffsetDateTime::now_utc() - created;
    assert!(
        skew.abs() <= CLOCK_TOLERANCE,
        "session created_at is {skew} away from the clock"
    );

    assert_eq!(
        get_with_token(process.address(), "/v1/tickets", &token).status(),
        200,
        "the issued token on GET /v1/tickets"
    );
}

#[tokio::test]
async fn only_the_digest_is_stored() {
    let directory = TestDirectory::create("accounts-sign-in-digest");
    let mut process = Process::spawn(&directory, &[]);
    process.wait_until_serving();
    let (email, account_id) = sign_up_customer(process.address());
    let token = issued_token(&sign_in(process.address(), &email, PASSWORD));

    let rows = session_rows_for_account(&directory.database_path(), &account_id).await;
    let digest = token_digest(&token);
    assert!(
        rows.iter().any(|row| row[DIGEST] == digest),
        "no session row holds the SHA-256 digest of the token"
    );
    for cell in rows.iter().flatten() {
        assert!(
            !cell.contains(&token),
            "a session column holds the token text: {cell}"
        );
    }
}

#[tokio::test]
async fn sign_in_deletes_the_accounts_expired_sessions() {
    let directory = TestDirectory::create("accounts-sign-in-expired");
    let mut process = Process::spawn(&directory, &[]);
    process.wait_until_serving();
    let (email, account_id) = sign_up_customer(process.address());
    let first = issued_token(&sign_in(process.address(), &email, PASSWORD));
    let second = issued_token(&sign_in(process.address(), &email, PASSWORD));
    let database = directory.database_path();
    let minute_ago = (OffsetDateTime::now_utc() - Duration::minutes(1))
        .format(&Rfc3339)
        .expect("format the expiry");
    set_session_expiry(&database, &token_digest(&first), &minute_ago).await;

    let third = issued_token(&sign_in(process.address(), &email, PASSWORD));

    let mut digests: Vec<String> = session_rows_for_account(&database, &account_id)
        .await
        .into_iter()
        .map(|row| row[DIGEST].clone())
        .collect();
    digests.sort_unstable();
    let mut expected = vec![token_digest(&second), token_digest(&third)];
    expected.sort_unstable();
    assert_eq!(digests, expected, "the session rows after the third sign in");

    let refused = get_with_token(process.address(), "/v1/tickets", &first);
    assert_eq!(refused.status(), 401, "the expired token on GET /v1/tickets");
    assert_eq!(refused.json()["code"], json!("authorization_invalid"));
}
