use serde_json::{Value, json};

use crate::harness::caller::{
    TICKETS_PATH, agent_token, customer_token, get_with_token, post_ticket, sign_up_customer,
};
use crate::harness::directory::TestDirectory;
use crate::harness::process::Process;

const VALID_TITLE: &str = "Printer down";
const VALID_DESCRIPTION: &str = "It is on fire";
const TITLE_LIMIT_CHARS: usize = 200;
const DESCRIPTION_LIMIT_CHARS: usize = 10_000;
const REQUEST_INVALID_CODE: &str = "request_invalid";
const INVALID_FIELDS_DETAIL: &str = "The request has invalid fields.";
const PERMISSION_REQUIRED_CODE: &str = "permission_required";
const AGENT_REFUSAL_DETAIL: &str = "Agents do not open tickets.";

struct RefusedTicket {
    label: &'static str,
    title: String,
    description: String,
    errors: Value,
}

fn refused_tickets() -> Vec<RefusedTicket> {
    vec![
        RefusedTicket {
            label: "blank title",
            title: "   ".to_owned(),
            description: VALID_DESCRIPTION.to_owned(),
            errors: json!([{"field": "title", "message": "title must not be empty"}]),
        },
        RefusedTicket {
            label: "title one character past the limit",
            title: "a".repeat(TITLE_LIMIT_CHARS + 1),
            description: VALID_DESCRIPTION.to_owned(),
            errors: json!([{
                "field": "title",
                "message": "title must be at most 200 characters"
            }]),
        },
        RefusedTicket {
            label: "empty description",
            title: VALID_TITLE.to_owned(),
            description: String::new(),
            errors: json!([{"field": "description", "message": "description must not be empty"}]),
        },
        RefusedTicket {
            label: "description one character past the limit",
            title: VALID_TITLE.to_owned(),
            description: "d".repeat(DESCRIPTION_LIMIT_CHARS + 1),
            errors: json!([{
                "field": "description",
                "message": "description must be at most 10000 characters"
            }]),
        },
        RefusedTicket {
            label: "blank title and empty description",
            title: "   ".to_owned(),
            description: String::new(),
            errors: json!([
                {"field": "title", "message": "title must not be empty"},
                {"field": "description", "message": "description must not be empty"}
            ]),
        },
    ]
}

#[tokio::test]
async fn invalid_fields_are_refused_one_entry_per_field() {
    let directory = TestDirectory::create("tickets-open-invalid");
    let mut process = Process::spawn(&directory, &[]);
    process.wait_until_serving();
    let (email, _) = sign_up_customer(process.address());
    let token = customer_token(process.address(), &email);
    let authorization = format!("Bearer {token}");

    for case in refused_tickets() {
        let body = json!({"title": case.title, "description": case.description});
        let refused = post_ticket(process.address(), Some(&authorization), &body);
        assert_eq!(refused.status(), 400, "{}: status", case.label);
        let refused_body = refused.json();
        assert_eq!(
            refused_body["code"],
            json!(REQUEST_INVALID_CODE),
            "{}: code",
            case.label
        );
        assert_eq!(
            refused_body["detail"],
            json!(INVALID_FIELDS_DETAIL),
            "{}: detail",
            case.label
        );
        assert_eq!(
            refused_body["errors"], case.errors,
            "{}: errors",
            case.label
        );
    }

    let listed = get_with_token(process.address(), TICKETS_PATH, &token);
    assert_eq!(listed.status(), 200, "the customer's list");
    assert_eq!(
        listed.json()["items"],
        json!([]),
        "a refused open left a ticket"
    );
}

#[tokio::test]
async fn the_agent_cannot_open_a_ticket() {
    let directory = TestDirectory::create("tickets-open-agent");
    let mut process = Process::spawn(&directory, &[]);
    process.wait_until_serving();
    let token = agent_token(&process);
    let authorization = format!("Bearer {token}");
    let body = json!({"title": VALID_TITLE, "description": VALID_DESCRIPTION});

    let refused = post_ticket(process.address(), Some(&authorization), &body);
    assert_eq!(refused.status(), 403, "the agent's open");
    let refused_body = refused.json();
    assert_eq!(
        refused_body["code"],
        json!(PERMISSION_REQUIRED_CODE),
        "the agent's open code"
    );
    assert_eq!(
        refused_body["detail"],
        json!(AGENT_REFUSAL_DETAIL),
        "the agent's open detail"
    );

    let listed = get_with_token(process.address(), TICKETS_PATH, &token);
    assert_eq!(listed.status(), 200, "the agent's list");
    assert_eq!(
        listed.json()["items"],
        json!([]),
        "the agent's refused open left a ticket"
    );
}
