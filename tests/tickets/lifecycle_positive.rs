use serde_json::{Value, json};

use crate::harness::caller::{
    agent_token, applied_change, customer_token, open_ticket_as, sign_up_customer, ticket_id,
    ticket_read,
};
use crate::harness::directory::TestDirectory;
use crate::harness::process::Process;
use crate::harness::records::account_ids_with_role;
use crate::harness::values::{parse_utc, without_request_fields};

const AGENT_ROLE: &str = "agent";
const TICKET_TITLE: &str = "Walk the states";
const IDENTITY_FIELDS: [&str; 5] = ["id", "opened_by", "title", "description", "created_at"];

struct Step {
    action: &'static str,
    by_agent: bool,
    status: &'static str,
    assigned_to_agent: bool,
    resolved: bool,
}

const STEPS: [Step; 5] = [
    Step {
        action: "take",
        by_agent: true,
        status: "in_progress",
        assigned_to_agent: true,
        resolved: false,
    },
    Step {
        action: "resolve",
        by_agent: true,
        status: "resolved",
        assigned_to_agent: true,
        resolved: true,
    },
    Step {
        action: "reopen",
        by_agent: false,
        status: "open",
        assigned_to_agent: false,
        resolved: false,
    },
    Step {
        action: "take",
        by_agent: true,
        status: "in_progress",
        assigned_to_agent: true,
        resolved: false,
    },
    Step {
        action: "resolve",
        by_agent: true,
        status: "resolved",
        assigned_to_agent: true,
        resolved: true,
    },
];

fn assert_identity_kept(read: &Value, opened: &Value, label: &str) {
    for field in IDENTITY_FIELDS {
        assert_eq!(read[field], opened[field], "{label}: {field}");
    }
}

fn assert_updated_later(read: &Value, previous: &Value, label: &str) {
    let now = parse_utc(read["updated_at"].as_str().expect("updated_at is text"));
    let before = parse_utc(previous["updated_at"].as_str().expect("updated_at is text"));
    assert!(now > before, "{label}: updated_at did not move forward");
}

#[tokio::test]
async fn a_ticket_walks_every_state_change_inside_the_window() {
    let directory = TestDirectory::create("tickets-lifecycle-walk");
    let mut process = Process::spawn(&directory, &[]);
    process.wait_until_serving();
    let address = process.address();
    let (email, _) = sign_up_customer(address);
    let opener = customer_token(address, &email);
    let agent = agent_token(&process);
    let agent_id = account_ids_with_role(&directory.database_path(), AGENT_ROLE).await[0].clone();

    let opened = open_ticket_as(address, &opener, TICKET_TITLE);
    let id = ticket_id(&opened);
    let mut previous = opened.clone();
    let mut first_resolved_at: Option<String> = None;

    for (position, step) in STEPS.iter().enumerate() {
        let label = format!("step {} ({})", position + 1, step.action);
        let actor = if step.by_agent { &agent } else { &opener };
        let changed = applied_change(address, actor, &id, step.action);
        let read = ticket_read(address, &opener, &id);
        assert_eq!(
            without_request_fields(&read),
            without_request_fields(&changed),
            "{label}: the read matches the change"
        );

        assert_eq!(read["status"], json!(step.status), "{label}: status");
        let expected_assignee = if step.assigned_to_agent {
            json!(agent_id)
        } else {
            json!(null)
        };
        assert_eq!(
            read["assigned_to"], expected_assignee,
            "{label}: assigned_to"
        );
        assert_eq!(read["closed_at"], json!(null), "{label}: closed_at");
        assert_identity_kept(&read, &opened, &label);
        assert_updated_later(&read, &previous, &label);

        if step.resolved {
            assert_eq!(
                read["resolved_at"], read["updated_at"],
                "{label}: resolved_at equals updated_at"
            );
            match &first_resolved_at {
                None => {
                    first_resolved_at = Some(read["resolved_at"].as_str().expect("text").to_owned())
                }
                Some(first) => assert!(
                    parse_utc(read["resolved_at"].as_str().expect("text")) > parse_utc(first),
                    "{label}: resolved_at did not move past the first resolution"
                ),
            }
        } else {
            assert_eq!(read["resolved_at"], json!(null), "{label}: resolved_at");
        }

        previous = read;
    }
}
