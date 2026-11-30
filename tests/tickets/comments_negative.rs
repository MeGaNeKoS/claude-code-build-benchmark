use serde_json::{Value, json};
use uuid::Uuid;

use crate::harness::caller::{
    add_comment, add_comment_raw, customer_token, get_ticket, list_comments, listed_comments,
    open_ticket_as, sign_up_customer, ticket_id,
};
use crate::harness::directory::TestDirectory;
use crate::harness::process::Process;
use crate::harness::values::without_request_fields;

const REQUEST_INVALID_CODE: &str = "request_invalid";
const INVALID_FIELDS_DETAIL: &str = "The request has invalid fields.";
const MISSING_FIELD_DETAIL: &str =
    "The request body lacks a field or has a field of the wrong type.";
const NOT_JSON_DETAIL: &str = "The request body is not valid JSON.";
const BODY_FIELD: &str = "body";
const BLANK_RULE: &str = "comment must not be empty";
const TOO_LONG_RULE: &str = "comment must be at most 5000 characters";
const TOO_LONG_CHARS: usize = 5_001;
const NOT_FOUND_CODE: &str = "not_found";
const NOT_FOUND_DETAIL: &str = "No ticket with this id is visible to you.";
const LIMIT_FIELD: &str = "limit";
const LIMIT_RULE: &str = "limit must be a whole number from 1 to 100";
const CURSOR_FIELD: &str = "cursor";
const CURSOR_RULE: &str = "cursor must be a cursor from a previous page";
const ID_FIELD: &str = "id";
const ID_RULE: &str = "id must be a ticket id";
const UNKNOWN_CURSOR: &str = "AAAAAAAAAAAAAAAAAAAAAA";
const THREE_COMMENTS: usize = 3;

struct RefusedComment {
    label: &'static str,
    body: Vec<u8>,
    detail: &'static str,
    errors: Value,
}

fn refused_comments() -> Vec<RefusedComment> {
    vec![
        RefusedComment {
            label: "blank body",
            body: json!({"body": "   "}).to_string().into_bytes(),
            detail: INVALID_FIELDS_DETAIL,
            errors: json!([{"field": BODY_FIELD, "message": BLANK_RULE}]),
        },
        RefusedComment {
            label: "body one character past the limit",
            body: json!({"body": "a".repeat(TOO_LONG_CHARS)})
                .to_string()
                .into_bytes(),
            detail: INVALID_FIELDS_DETAIL,
            errors: json!([{"field": BODY_FIELD, "message": TOO_LONG_RULE}]),
        },
        RefusedComment {
            label: "empty object",
            body: b"{}".to_vec(),
            detail: MISSING_FIELD_DETAIL,
            errors: json!([]),
        },
        RefusedComment {
            label: "text that is not JSON",
            body: b"not json".to_vec(),
            detail: NOT_JSON_DETAIL,
            errors: json!([]),
        },
    ]
}

#[tokio::test]
async fn invalid_comment_bodies_are_refused() {
    let directory = TestDirectory::create("tickets-comments-invalid");
    let mut process = Process::spawn(&directory, &[]);
    process.wait_until_serving();
    let address = process.address();
    let (email, _) = sign_up_customer(address);
    let opener = customer_token(address, &email);
    let id = ticket_id(&open_ticket_as(address, &opener, "Thread"));
    let before = get_ticket(address, &opener, &id).json();

    for case in refused_comments() {
        let refused = add_comment_raw(address, &opener, &id, &case.body);
        assert_eq!(refused.status(), 400, "{}: status", case.label);
        let body = refused.json();
        assert_eq!(
            body["code"],
            json!(REQUEST_INVALID_CODE),
            "{}: code",
            case.label
        );
        assert_eq!(body["detail"], json!(case.detail), "{}: detail", case.label);
        assert_eq!(body["errors"], case.errors, "{}: errors", case.label);
    }

    let listing = listed_comments(address, &opener, &id, &[]);
    assert_eq!(listing["items"], json!([]), "a refused comment was stored");
    let after = get_ticket(address, &opener, &id).json();
    assert_eq!(
        after["updated_at"], before["updated_at"],
        "the ticket moved"
    );
}

#[tokio::test]
async fn a_hidden_ticket_comments_answer_as_a_missing_ticket() {
    let directory = TestDirectory::create("tickets-comments-hidden");
    let mut process = Process::spawn(&directory, &[]);
    process.wait_until_serving();
    let address = process.address();
    let (a_email, _) = sign_up_customer(address);
    let (b_email, _) = sign_up_customer(address);
    let a_token = customer_token(address, &a_email);
    let b_token = customer_token(address, &b_email);
    let hidden = ticket_id(&open_ticket_as(address, &b_token, "B's ticket"));
    let fresh = Uuid::now_v7().to_string();
    let comment = json!({"body": "Let me in"});

    let hidden_post = add_comment(address, &a_token, &hidden, &comment);
    let hidden_read = list_comments(address, &a_token, &hidden, &[]);
    let fresh_post = add_comment(address, &a_token, &fresh, &comment);
    let fresh_read = list_comments(address, &a_token, &fresh, &[]);

    let answers = [
        ("post to a hidden ticket", hidden_post),
        ("read of a hidden ticket", hidden_read),
        ("post to a missing ticket", fresh_post),
        ("read of a missing ticket", fresh_read),
    ];
    let mut bodies = Vec::new();
    for (label, response) in answers {
        assert_eq!(response.status(), 404, "{label}: status");
        let body = response.json();
        assert_eq!(body["code"], json!(NOT_FOUND_CODE), "{label}: code");
        assert_eq!(body["detail"], json!(NOT_FOUND_DETAIL), "{label}: detail");
        bodies.push(without_request_fields(&body));
    }
    let (first, rest) = bodies.split_first().expect("four answers were checked");
    for body in rest {
        assert_eq!(body, first, "the hidden and missing bodies differ");
    }

    let owner_listing = listed_comments(address, &b_token, &hidden, &[]);
    assert_eq!(
        owner_listing["items"],
        json!([]),
        "the hidden ticket gained a comment"
    );
}

struct RefusedPage {
    label: &'static str,
    ticket_id: String,
    query: Vec<(&'static str, String)>,
    field: &'static str,
    rule: &'static str,
}

#[tokio::test]
async fn bad_comment_paging_is_refused() {
    let directory = TestDirectory::create("tickets-comments-bad-paging");
    let mut process = Process::spawn(&directory, &[]);
    process.wait_until_serving();
    let address = process.address();
    let (email, _) = sign_up_customer(address);
    let opener = customer_token(address, &email);
    let x = ticket_id(&open_ticket_as(address, &opener, "Ticket X"));
    let y = ticket_id(&open_ticket_as(address, &opener, "Ticket Y"));
    for ticket in [&x, &y] {
        for number in 1..=THREE_COMMENTS {
            let posted = add_comment(
                address,
                &opener,
                ticket,
                &json!({"body": format!("note {number}")}),
            );
            assert_eq!(posted.status(), 201, "comment {number}");
        }
    }
    let y_page = listed_comments(address, &opener, &y, &[("limit", "1")]);
    let y_cursor = y_page["next_cursor"]
        .as_str()
        .expect("Y's first page has a cursor")
        .to_owned();

    let cases = [
        RefusedPage {
            label: "limit of 0",
            ticket_id: x.clone(),
            query: vec![(LIMIT_FIELD, "0".to_owned())],
            field: LIMIT_FIELD,
            rule: LIMIT_RULE,
        },
        RefusedPage {
            label: "cursor that names no comment",
            ticket_id: x.clone(),
            query: vec![(CURSOR_FIELD, UNKNOWN_CURSOR.to_owned())],
            field: CURSOR_FIELD,
            rule: CURSOR_RULE,
        },
        RefusedPage {
            label: "cursor from another ticket's comments",
            ticket_id: x.clone(),
            query: vec![(CURSOR_FIELD, y_cursor)],
            field: CURSOR_FIELD,
            rule: CURSOR_RULE,
        },
        RefusedPage {
            label: "ticket id that is not a UUID",
            ticket_id: "not-a-uuid".to_owned(),
            query: Vec::new(),
            field: ID_FIELD,
            rule: ID_RULE,
        },
    ];

    for case in &cases {
        let pairs: Vec<(&str, &str)> = case
            .query
            .iter()
            .map(|(name, value)| (*name, value.as_str()))
            .collect();
        let refused = list_comments(address, &opener, &case.ticket_id, &pairs);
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
    }
}
