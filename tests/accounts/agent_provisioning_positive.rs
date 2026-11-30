use serde_json::json;

use crate::harness::directory::TestDirectory;
use crate::harness::http::{Response, request_bytes, send_bytes};
use crate::harness::process::{
    AGENT_EMAIL_VARIABLE, AGENT_PASSWORD, AGENT_PASSWORD_VARIABLE, Process,
};
use crate::support::{
    account_ids_with_role, account_rows_by_email, get_with_token, issued_token, sign_in,
};

const TICKETS_PATH: &str = "/v1/tickets";
const CONFIGURED_EMAIL: &str = " Agent.One@Example.com ";
const NORMALIZED_EMAIL: &str = "agent.one@example.com";
const RESTART_EMAIL: &str = "agent.restart@example.com";
const FIRST_PASSWORD: &str = "agent-password-first-1";
const SECOND_PASSWORD: &str = "agent-password-second-2";
const AGENT_ROLE: &str = "agent";
const ROLE_COLUMN: usize = 1;
const PERMISSION_REQUIRED_CODE: &str = "permission_required";
const INVALID_CREDENTIALS_CODE: &str = "invalid_credentials";

fn open_ticket(address: std::net::SocketAddr, authorization: &str) -> Response {
    let body =
        json!({"title": "Printer offline", "description": "The office printer does not respond."});
    send_bytes(
        address,
        &request_bytes(
            "POST",
            TICKETS_PATH,
            &[
                ("Content-Type", "application/json".as_bytes()),
                ("Authorization", authorization.as_bytes()),
            ],
            body.to_string().as_bytes(),
        ),
    )
    .expect("post over HTTP")
}

#[tokio::test]
async fn the_agent_account_exists_from_config() {
    let directory = TestDirectory::create("accounts-agent-config");
    let mut process = Process::spawn(
        &directory,
        &[(AGENT_EMAIL_VARIABLE, Some(CONFIGURED_EMAIL))],
    );
    process.wait_until_serving();
    let database = directory.database_path();

    let rows = account_rows_by_email(&database, NORMALIZED_EMAIL).await;
    assert_eq!(rows.len(), 1, "accounts rows for the configured agent");
    assert_eq!(
        rows[0][ROLE_COLUMN], AGENT_ROLE,
        "the configured agent's role"
    );

    let token = issued_token(&sign_in(
        process.address(),
        NORMALIZED_EMAIL,
        AGENT_PASSWORD,
    ));
    let refused = open_ticket(process.address(), &format!("Bearer {token}"));
    assert_eq!(refused.status(), 403, "the agent token on POST /v1/tickets");
    assert_eq!(refused.json()["code"], json!(PERMISSION_REQUIRED_CODE));

    for request in 1..=3 {
        assert_eq!(
            get_with_token(process.address(), TICKETS_PATH, &token).status(),
            200,
            "agent GET /v1/tickets request {request}"
        );
    }

    process.stop();
    let captured: Vec<String> = process
        .stdout_lines()
        .into_iter()
        .chain(process.stderr_lines())
        .collect();
    assert!(
        captured.iter().all(|line| !line.contains(AGENT_PASSWORD)),
        "the agent password is in the captured output"
    );
}

#[tokio::test]
async fn a_restart_sets_the_agent_password_from_config() {
    let directory = TestDirectory::create("accounts-agent-restart");
    let mut first = Process::spawn(
        &directory,
        &[
            (AGENT_EMAIL_VARIABLE, Some(RESTART_EMAIL)),
            (AGENT_PASSWORD_VARIABLE, Some(FIRST_PASSWORD)),
        ],
    );
    first.wait_until_serving();
    let database = directory.database_path();
    let ids_before = account_ids_with_role(&database, AGENT_ROLE).await;
    assert_eq!(ids_before.len(), 1, "agent rows after the first start");
    first.stop();

    let mut second = Process::spawn(
        &directory,
        &[
            (AGENT_EMAIL_VARIABLE, Some(RESTART_EMAIL)),
            (AGENT_PASSWORD_VARIABLE, Some(SECOND_PASSWORD)),
        ],
    );
    second.wait_until_serving();
    assert_eq!(
        sign_in(second.address(), RESTART_EMAIL, SECOND_PASSWORD).status(),
        201,
        "sign in with the new password"
    );
    let old = sign_in(second.address(), RESTART_EMAIL, FIRST_PASSWORD);
    assert_eq!(old.status(), 401, "sign in with the old password");
    assert_eq!(old.json()["code"], json!(INVALID_CREDENTIALS_CODE));
    assert_eq!(
        account_ids_with_role(&database, AGENT_ROLE).await,
        ids_before,
        "the agent row changed or was duplicated on restart"
    );
}
