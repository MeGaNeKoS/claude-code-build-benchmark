use std::net::SocketAddr;

use serde_json::{Value, json};
use uuid::Uuid;

use crate::harness::caller::{
    agent_token, customer_token, open_ticket_as, sign_up_customer, ticket_action, ticket_id,
    ticket_read,
};
use crate::harness::directory::TestDirectory;
use crate::harness::process::Process;
use crate::harness::values::without_request_fields;

const TAKE_ACTION: &str = "take";
const RESOLVE_ACTION: &str = "resolve";
const REOPEN_ACTION: &str = "reopen";
const TRANSITION_REFUSED_CODE: &str = "ticket_transition_refused";
const PERMISSION_REQUIRED_CODE: &str = "permission_required";
const NOT_FOUND_CODE: &str = "not_found";
const NOT_FOUND_DETAIL: &str = "No ticket with this id is visible to you.";
const REQUEST_INVALID_CODE: &str = "request_invalid";
const ID_FIELD: &str = "id";
const ID_RULE: &str = "id must be a ticket id";
const NON_UUID_ID: &str = "not-a-uuid";
const REACH_TITLE: &str = "Reach a state";

struct Callers<'a> {
    address: SocketAddr,
    opener: &'a str,
    agent: &'a str,
}

impl Callers<'_> {
    fn token_for(&self, by_agent: bool) -> &str {
        if by_agent { self.agent } else { self.opener }
    }
}

struct Change {
    label: &'static str,
    reaches: &'static [&'static str],
    action: &'static str,
    by_agent: bool,
    detail: &'static str,
}

fn ticket_reaching(callers: &Callers, reaches: &[&str]) -> String {
    let id = ticket_id(&open_ticket_as(
        callers.address,
        callers.opener,
        REACH_TITLE,
    ));
    for action in reaches {
        let response = ticket_action(callers.address, callers.agent, &id, action);
        assert_eq!(
            response.status(),
            200,
            "reaching the state through {action}"
        );
    }
    id
}

const WRONG_STATUS_CHANGES: [Change; 6] = [
    Change {
        label: "resolve an open ticket",
        reaches: &[],
        action: RESOLVE_ACTION,
        by_agent: true,
        detail: "ticket is open; only an in_progress ticket can be resolved",
    },
    Change {
        label: "reopen an open ticket",
        reaches: &[],
        action: REOPEN_ACTION,
        by_agent: false,
        detail: "ticket is open; only a resolved ticket can be reopened",
    },
    Change {
        label: "take an in_progress ticket",
        reaches: &[TAKE_ACTION],
        action: TAKE_ACTION,
        by_agent: true,
        detail: "ticket is in_progress; only an open ticket can be taken",
    },
    Change {
        label: "reopen an in_progress ticket",
        reaches: &[TAKE_ACTION],
        action: REOPEN_ACTION,
        by_agent: false,
        detail: "ticket is in_progress; only a resolved ticket can be reopened",
    },
    Change {
        label: "take a resolved ticket",
        reaches: &[TAKE_ACTION, RESOLVE_ACTION],
        action: TAKE_ACTION,
        by_agent: true,
        detail: "ticket is resolved; only an open ticket can be taken",
    },
    Change {
        label: "resolve a resolved ticket",
        reaches: &[TAKE_ACTION, RESOLVE_ACTION],
        action: RESOLVE_ACTION,
        by_agent: true,
        detail: "ticket is resolved; only an in_progress ticket can be resolved",
    },
];

const WRONG_ROLE_CHANGES: [Change; 3] = [
    Change {
        label: "the opener takes an open ticket",
        reaches: &[],
        action: TAKE_ACTION,
        by_agent: false,
        detail: "Only an agent can take a ticket.",
    },
    Change {
        label: "the opener resolves an in_progress ticket",
        reaches: &[TAKE_ACTION],
        action: RESOLVE_ACTION,
        by_agent: false,
        detail: "Only an agent can resolve a ticket.",
    },
    Change {
        label: "the agent reopens a resolved ticket",
        reaches: &[TAKE_ACTION, RESOLVE_ACTION],
        action: REOPEN_ACTION,
        by_agent: true,
        detail: "Only the customer who opened a ticket can reopen it.",
    },
];

#[tokio::test]
async fn a_change_from_the_wrong_status_is_refused_with_the_status_named() {
    let directory = TestDirectory::create("tickets-lifecycle-status");
    let mut process = Process::spawn(&directory, &[]);
    process.wait_until_serving();
    let address = process.address();
    let (email, _) = sign_up_customer(address);
    let opener = customer_token(address, &email);
    let agent = agent_token(&process);
    let callers = Callers {
        address,
        opener: &opener,
        agent: &agent,
    };

    for case in &WRONG_STATUS_CHANGES {
        let id = ticket_reaching(&callers, case.reaches);
        let before = ticket_read(address, &opener, &id);
        let refused = ticket_action(address, callers.token_for(case.by_agent), &id, case.action);
        assert_eq!(refused.status(), 409, "{}: status", case.label);
        let body = refused.json();
        assert_eq!(
            body["code"],
            json!(TRANSITION_REFUSED_CODE),
            "{}: code",
            case.label
        );
        assert_eq!(body["detail"], json!(case.detail), "{}: detail", case.label);
        assert_eq!(
            ticket_read(address, &opener, &id),
            before,
            "{}: the read after the refusal",
            case.label
        );
    }
}

#[tokio::test]
async fn a_change_by_the_wrong_role_is_refused() {
    let directory = TestDirectory::create("tickets-lifecycle-role");
    let mut process = Process::spawn(&directory, &[]);
    process.wait_until_serving();
    let address = process.address();
    let (email, _) = sign_up_customer(address);
    let opener = customer_token(address, &email);
    let agent = agent_token(&process);
    let callers = Callers {
        address,
        opener: &opener,
        agent: &agent,
    };

    for case in &WRONG_ROLE_CHANGES {
        let id = ticket_reaching(&callers, case.reaches);
        let before = ticket_read(address, &opener, &id);
        let refused = ticket_action(address, callers.token_for(case.by_agent), &id, case.action);
        assert_eq!(refused.status(), 403, "{}: status", case.label);
        let body = refused.json();
        assert_eq!(
            body["code"],
            json!(PERMISSION_REQUIRED_CODE),
            "{}: code",
            case.label
        );
        assert_eq!(body["detail"], json!(case.detail), "{}: detail", case.label);
        assert_eq!(
            ticket_read(address, &opener, &id),
            before,
            "{}: the read after the refusal",
            case.label
        );
    }
}

struct Attempt<'a> {
    label: &'static str,
    token: &'a str,
    action: &'static str,
    id: &'a str,
}

#[tokio::test]
async fn a_change_on_a_hidden_or_missing_ticket_answers_404() {
    let directory = TestDirectory::create("tickets-lifecycle-hidden");
    let mut process = Process::spawn(&directory, &[]);
    process.wait_until_serving();
    let address = process.address();
    let (a_email, _) = sign_up_customer(address);
    let (b_email, _) = sign_up_customer(address);
    let a_token = customer_token(address, &a_email);
    let b_token = customer_token(address, &b_email);
    let agent = agent_token(&process);
    let b_callers = Callers {
        address,
        opener: &b_token,
        agent: &agent,
    };
    let b_open = ticket_reaching(&b_callers, &[]);
    let b_in_progress = ticket_reaching(&b_callers, &[TAKE_ACTION]);
    let b_resolved = ticket_reaching(&b_callers, &[TAKE_ACTION, RESOLVE_ACTION]);
    let b_tickets_before = [
        ticket_read(address, &b_token, &b_open),
        ticket_read(address, &b_token, &b_in_progress),
        ticket_read(address, &b_token, &b_resolved),
    ];
    let fresh = Uuid::now_v7().to_string();

    let attempts = [
        Attempt {
            label: "A takes B's open ticket",
            token: &a_token,
            action: TAKE_ACTION,
            id: &b_open,
        },
        Attempt {
            label: "A resolves B's in_progress ticket",
            token: &a_token,
            action: RESOLVE_ACTION,
            id: &b_in_progress,
        },
        Attempt {
            label: "A reopens B's resolved ticket",
            token: &a_token,
            action: REOPEN_ACTION,
            id: &b_resolved,
        },
        Attempt {
            label: "the agent takes a missing ticket",
            token: &agent,
            action: TAKE_ACTION,
            id: &fresh,
        },
        Attempt {
            label: "the agent resolves a missing ticket",
            token: &agent,
            action: RESOLVE_ACTION,
            id: &fresh,
        },
        Attempt {
            label: "A customer reopens a missing ticket",
            token: &a_token,
            action: REOPEN_ACTION,
            id: &fresh,
        },
    ];

    let mut bodies: Vec<Value> = Vec::new();
    for attempt in &attempts {
        let refused = ticket_action(address, attempt.token, attempt.id, attempt.action);
        assert_eq!(refused.status(), 404, "{}: status", attempt.label);
        let body = refused.json();
        assert_eq!(
            body["code"],
            json!(NOT_FOUND_CODE),
            "{}: code",
            attempt.label
        );
        assert_eq!(
            body["detail"],
            json!(NOT_FOUND_DETAIL),
            "{}: detail",
            attempt.label
        );
        bodies.push(without_request_fields(&body));
    }
    let (first, rest) = bodies.split_first().expect("the attempts were made");
    for body in rest {
        assert_eq!(body, first, "the 404 bodies differ");
    }

    let b_tickets_after = [
        ticket_read(address, &b_token, &b_open),
        ticket_read(address, &b_token, &b_in_progress),
        ticket_read(address, &b_token, &b_resolved),
    ];
    assert_eq!(
        b_tickets_after, b_tickets_before,
        "B's tickets after A's attempts"
    );
}

#[tokio::test]
async fn a_change_with_a_non_uuid_id_is_refused() {
    let directory = TestDirectory::create("tickets-lifecycle-id");
    let mut process = Process::spawn(&directory, &[]);
    process.wait_until_serving();
    let address = process.address();
    let (email, _) = sign_up_customer(address);
    let opener = customer_token(address, &email);
    let agent = agent_token(&process);

    let rows = [
        (agent.as_str(), TAKE_ACTION),
        (agent.as_str(), RESOLVE_ACTION),
        (opener.as_str(), REOPEN_ACTION),
    ];
    for (token, action) in rows {
        let refused = ticket_action(address, token, NON_UUID_ID, action);
        assert_eq!(refused.status(), 400, "{action}: status");
        let body = refused.json();
        assert_eq!(body["code"], json!(REQUEST_INVALID_CODE), "{action}: code");
        assert_eq!(
            body["errors"],
            json!([{"field": ID_FIELD, "message": ID_RULE}]),
            "{action}: errors"
        );
    }
}
