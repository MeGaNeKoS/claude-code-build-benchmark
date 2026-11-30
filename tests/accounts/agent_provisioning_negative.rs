use serde_json::json;

use crate::harness::caller::{PASSWORD, sign_up};
use crate::harness::directory::TestDirectory;
use crate::harness::process::{
    AGENT_EMAIL_VARIABLE, AGENT_PASSWORD, AGENT_PASSWORD_VARIABLE, Process,
};
use crate::harness::records::account_rows_by_email;

const TAKEN_EMAIL: &str = "taken@example.com";
const CUSTOMER_ROLE: &str = "customer";
const ROLE_COLUMN: usize = 1;
const EXIT_CODE_FOR_CONFIG_REFUSAL: i32 = 1;
const ELEVEN_CHARACTER_PASSWORD: &str = "eleven-char";

struct RefusedConfig {
    label: &'static str,
    overrides: &'static [(&'static str, Option<&'static str>)],
    expected_text: &'static str,
    password_value: &'static str,
}

const REFUSED_CONFIGS: [RefusedConfig; 4] = [
    RefusedConfig {
        label: "email unset",
        overrides: &[(AGENT_EMAIL_VARIABLE, None)],
        expected_text: "TICKET_DESK_AGENT_EMAIL: is required",
        password_value: AGENT_PASSWORD,
    },
    RefusedConfig {
        label: "password unset",
        overrides: &[(AGENT_PASSWORD_VARIABLE, None)],
        expected_text: "TICKET_DESK_AGENT_PASSWORD: is required",
        password_value: AGENT_PASSWORD,
    },
    RefusedConfig {
        label: "email without an @",
        overrides: &[(AGENT_EMAIL_VARIABLE, Some("no-at-sign"))],
        expected_text: "TICKET_DESK_AGENT_EMAIL: email must contain exactly one @",
        password_value: AGENT_PASSWORD,
    },
    RefusedConfig {
        label: "password of 11 characters",
        overrides: &[(AGENT_PASSWORD_VARIABLE, Some(ELEVEN_CHARACTER_PASSWORD))],
        expected_text: "TICKET_DESK_AGENT_PASSWORD: password must be 12 to 128 characters",
        password_value: ELEVEN_CHARACTER_PASSWORD,
    },
];

#[tokio::test]
async fn bad_agent_config_exits_before_listening() {
    for case in &REFUSED_CONFIGS {
        let directory = TestDirectory::create("accounts-agent-bad-config");
        let mut process = Process::spawn(&directory, case.overrides);
        let exit = process.wait_for_exit();
        assert_eq!(
            exit.code,
            Some(EXIT_CODE_FOR_CONFIG_REFUSAL),
            "{}: exit code",
            case.label
        );
        assert!(
            exit.stderr.contains(case.expected_text),
            "{}: stderr does not contain `{}`; stderr: {}",
            case.label,
            case.expected_text,
            exit.stderr
        );
        assert!(
            !exit.stderr.contains(case.password_value),
            "{}: stderr contains the password value",
            case.label
        );
    }
}

#[tokio::test]
async fn an_email_that_belongs_to_a_customer_stops_startup() {
    let directory = TestDirectory::create("accounts-agent-customer");
    let mut customer_service = Process::spawn(&directory, &[]);
    customer_service.wait_until_serving();
    let sign_up_body = json!({"email": TAKEN_EMAIL, "password": PASSWORD});
    assert_eq!(
        sign_up(customer_service.address(), &sign_up_body).status(),
        201,
        "sign up of the customer"
    );
    let database = directory.database_path();
    let before = account_rows_by_email(&database, TAKEN_EMAIL).await;
    assert_eq!(before.len(), 1, "customer rows before the agent start");
    assert_eq!(
        before[0][ROLE_COLUMN], CUSTOMER_ROLE,
        "the role before the agent start"
    );
    customer_service.stop();

    let mut agent_service =
        Process::spawn(&directory, &[(AGENT_EMAIL_VARIABLE, Some(TAKEN_EMAIL))]);
    let exit = agent_service.wait_for_exit();
    assert_eq!(exit.code, Some(EXIT_CODE_FOR_CONFIG_REFUSAL), "exit code");
    assert!(
        exit.stderr
            .contains("TICKET_DESK_AGENT_EMAIL: the email belongs to a customer account"),
        "stderr does not name the customer account; stderr: {}",
        exit.stderr
    );
    assert_eq!(
        account_rows_by_email(&database, TAKEN_EMAIL).await,
        before,
        "the customer row changed"
    );
}
