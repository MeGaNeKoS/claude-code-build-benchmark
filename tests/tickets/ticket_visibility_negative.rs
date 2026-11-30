use serde_json::{Value, json};
use uuid::Uuid;

use crate::harness::caller::{
    agent_token, customer_token, get_ticket, list_tickets, open_ticket_as, sign_up_customer,
    ticket_id,
};
use crate::harness::directory::TestDirectory;
use crate::harness::process::Process;
use crate::harness::values::without_request_fields;

const REQUEST_INVALID_CODE: &str = "request_invalid";
const LIMIT_FIELD: &str = "limit";
const LIMIT_RULE: &str = "limit must be a whole number from 1 to 100";
const CURSOR_FIELD: &str = "cursor";
const CURSOR_RULE: &str = "cursor must be a cursor from a previous page";
const NAMED_NOTHING_CURSOR: &str = "AAAAAAAAAAAAAAAAAAAAAA";
const NOT_FOUND_CODE: &str = "not_found";
const NOT_FOUND_DETAIL: &str = "No ticket with this id is visible to you.";
const ID_FIELD: &str = "id";
const ID_RULE: &str = "id must be a ticket id";

struct RefusedPage {
    label: &'static str,
    query: Vec<(&'static str, String)>,
    field: &'static str,
    rule: &'static str,
}

#[tokio::test]
async fn bad_paging_input_is_refused() {
    let directory = TestDirectory::create("tickets-visibility-bad-paging");
    let mut process = Process::spawn(&directory, &[]);
    process.wait_until_serving();
    let address = process.address();
    let (a_email, _) = sign_up_customer(address);
    let (b_email, _) = sign_up_customer(address);
    let a_token = customer_token(address, &a_email);
    let b_token = customer_token(address, &b_email);
    let agent = agent_token(&process);
    open_ticket_as(address, &a_token, "A first");
    open_ticket_as(address, &a_token, "A second");
    open_ticket_as(address, &b_token, "B first");
    let agent_page = list_tickets(address, &agent, &[("limit", "1")]);
    let agent_page_body: Value = agent_page.json();
    let foreign_cursor = agent_page_body["next_cursor"]
        .as_str()
        .expect("the agent's page has a cursor")
        .to_owned();

    let cases = [
        RefusedPage {
            label: "limit of 0",
            query: vec![(LIMIT_FIELD, "0".to_owned())],
            field: LIMIT_FIELD,
            rule: LIMIT_RULE,
        },
        RefusedPage {
            label: "limit of 101",
            query: vec![(LIMIT_FIELD, "101".to_owned())],
            field: LIMIT_FIELD,
            rule: LIMIT_RULE,
        },
        RefusedPage {
            label: "limit that is not a number",
            query: vec![(LIMIT_FIELD, "abc".to_owned())],
            field: LIMIT_FIELD,
            rule: LIMIT_RULE,
        },
        RefusedPage {
            label: "cursor that is not base64url",
            query: vec![(CURSOR_FIELD, "bogus!".to_owned())],
            field: CURSOR_FIELD,
            rule: CURSOR_RULE,
        },
        RefusedPage {
            label: "cursor that names no ticket",
            query: vec![(CURSOR_FIELD, NAMED_NOTHING_CURSOR.to_owned())],
            field: CURSOR_FIELD,
            rule: CURSOR_RULE,
        },
        RefusedPage {
            label: "cursor that names another customer's ticket",
            query: vec![(CURSOR_FIELD, foreign_cursor)],
            field: CURSOR_FIELD,
            rule: CURSOR_RULE,
        },
    ];

    let mut cursor_bodies = Vec::new();
    for case in &cases {
        let pairs: Vec<(&str, &str)> = case
            .query
            .iter()
            .map(|(name, value)| (*name, value.as_str()))
            .collect();
        let refused = list_tickets(address, &a_token, &pairs);
        assert_eq!(refused.status(), 400, "{}: status", case.label);
        let body = refused.json();
        assert_eq!(
            body["code"],
            json!(REQUEST_INVALID_CODE),
            "{}: code",
            case.label
        );
        assert_eq!(
            body["errors"],
            json!([{"field": case.field, "message": case.rule}]),
            "{}: errors",
            case.label
        );
        if case.field == CURSOR_FIELD {
            cursor_bodies.push(without_request_fields(&body));
        }
    }
    let (first, rest) = cursor_bodies
        .split_first()
        .expect("the cursor rows were checked");
    for body in rest {
        assert_eq!(body, first, "the cursor refusals differ");
    }
}

#[tokio::test]
async fn a_hidden_ticket_answers_as_a_missing_one() {
    let directory = TestDirectory::create("tickets-visibility-hidden");
    let mut process = Process::spawn(&directory, &[]);
    process.wait_until_serving();
    let address = process.address();
    let (a_email, _) = sign_up_customer(address);
    let (b_email, _) = sign_up_customer(address);
    let a_token = customer_token(address, &a_email);
    let b_token = customer_token(address, &b_email);
    let hidden = ticket_id(&open_ticket_as(address, &b_token, "B's ticket"));
    let fresh = Uuid::now_v7().to_string();

    let hidden_read = get_ticket(address, &a_token, &hidden);
    assert_eq!(hidden_read.status(), 404, "another customer's ticket");
    let hidden_body = hidden_read.json();
    assert_eq!(hidden_body["code"], json!(NOT_FOUND_CODE), "hidden code");
    assert_eq!(
        hidden_body["detail"],
        json!(NOT_FOUND_DETAIL),
        "hidden detail"
    );

    let missing_read = get_ticket(address, &a_token, &fresh);
    assert_eq!(missing_read.status(), 404, "a missing ticket");
    assert_eq!(
        without_request_fields(&missing_read.json()),
        without_request_fields(&hidden_body),
        "the hidden and missing bodies differ"
    );
}

#[tokio::test]
async fn a_non_uuid_id_is_refused() {
    let directory = TestDirectory::create("tickets-visibility-id");
    let mut process = Process::spawn(&directory, &[]);
    process.wait_until_serving();
    let (email, _) = sign_up_customer(process.address());
    let token = customer_token(process.address(), &email);

    let refused = get_ticket(process.address(), &token, "not-a-uuid");
    assert_eq!(refused.status(), 400, "a non UUID id");
    let body = refused.json();
    assert_eq!(body["code"], json!(REQUEST_INVALID_CODE), "the id code");
    assert_eq!(
        body["errors"],
        json!([{"field": ID_FIELD, "message": ID_RULE}]),
        "the id errors"
    );
}
