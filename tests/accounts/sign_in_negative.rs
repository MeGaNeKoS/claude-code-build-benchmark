use serde_json::json;

use crate::harness::caller::{PASSWORD, sign_in, sign_up};
use crate::harness::directory::TestDirectory;
use crate::harness::process::Process;
use crate::support::session_count;

const WRONG_PASSWORD: &str = "wrong-password-456";
const MAX_FAILED_SIGN_INS: usize = 5;
const LOCKOUT_WINDOW_SECONDS: u64 = 900;
const INVALID_CREDENTIALS_CODE: &str = "invalid_credentials";
const RATE_LIMITED_CODE: &str = "rate_limited";
const INCORRECT_DETAIL: &str = "The email or password is incorrect.";
const BEARER_CHALLENGE: &str = "Bearer";

fn body_without_per_request_fields(body: &serde_json::Value) -> serde_json::Value {
    let mut trimmed = body.clone();
    let object = trimmed
        .as_object_mut()
        .expect("the problem body is an object");
    object.remove("request_id");
    object.remove("instance");
    trimmed
}

#[tokio::test]
async fn wrong_password_and_unknown_email_answer_alike() {
    let directory = TestDirectory::create("accounts-sign-in-alike");
    let mut process = Process::spawn(&directory, &[]);
    process.wait_until_serving();
    let known = "known@example.com";
    let sign_up_body = json!({"email": known, "password": PASSWORD});
    assert_eq!(
        sign_up(process.address(), &sign_up_body).status(),
        201,
        "sign up"
    );
    let sessions_before = session_count(&directory.database_path()).await;

    let wrong_password = sign_in(process.address(), known, WRONG_PASSWORD);
    let unknown_email = sign_in(process.address(), "nobody@example.com", PASSWORD);

    for (label, response) in [
        ("wrong password", &wrong_password),
        ("unknown email", &unknown_email),
    ] {
        assert_eq!(response.status(), 401, "{label} status");
        assert_eq!(
            response.json()["code"],
            json!(INVALID_CREDENTIALS_CODE),
            "{label} code"
        );
        assert_eq!(
            response.header("www-authenticate"),
            Some(BEARER_CHALLENGE),
            "{label} challenge"
        );
    }
    assert_eq!(
        body_without_per_request_fields(&wrong_password.json()),
        body_without_per_request_fields(&unknown_email.json()),
        "the two refusals differ"
    );
    assert_eq!(
        wrong_password.json()["detail"],
        json!(INCORRECT_DETAIL),
        "the refusal detail"
    );
    assert_eq!(
        session_count(&directory.database_path()).await,
        sessions_before,
        "a refused sign in added a session"
    );
}

#[tokio::test]
async fn five_failures_lock_the_email() {
    let directory = TestDirectory::create("accounts-sign-in-lockout");
    let mut process = Process::spawn(&directory, &[]);
    process.wait_until_serving();
    let locked = "locked@example.com";
    let free = "free@example.com";
    for email in [locked, free] {
        let sign_up_body = json!({"email": email, "password": PASSWORD});
        assert_eq!(
            sign_up(process.address(), &sign_up_body).status(),
            201,
            "sign up of {email}"
        );
    }
    let sessions_before = session_count(&directory.database_path()).await;

    for attempt in 1..=MAX_FAILED_SIGN_INS {
        let refused = sign_in(process.address(), locked, WRONG_PASSWORD);
        assert_eq!(refused.status(), 401, "failed sign in {attempt}");
    }

    let locked_response = sign_in(process.address(), locked, PASSWORD);
    assert_eq!(
        locked_response.status(),
        429,
        "sixth sign in with the right password"
    );
    assert_eq!(locked_response.json()["code"], json!(RATE_LIMITED_CODE));
    let retry_after: u64 = locked_response
        .header("retry-after")
        .expect("the lockout answer has Retry-After")
        .parse()
        .expect("Retry-After is a whole number of seconds");
    assert!(
        retry_after > 0 && retry_after <= LOCKOUT_WINDOW_SECONDS,
        "Retry-After is {retry_after} seconds"
    );
    assert_eq!(
        session_count(&directory.database_path()).await,
        sessions_before,
        "the locked sign in added a session"
    );

    let free_response = sign_in(process.address(), free, PASSWORD);
    assert_eq!(
        free_response.status(),
        201,
        "another email with the right password"
    );

    process.stop();
    let mut restarted = Process::spawn(&directory, &[]);
    restarted.wait_until_serving();
    let after_restart = sign_in(restarted.address(), locked, PASSWORD);
    assert_eq!(after_restart.status(), 201, "locked email after a restart");
}
