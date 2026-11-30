use std::net::SocketAddr;

use serde_json::{Value, json};
use uuid::Uuid;

use super::http::{Response, post_json, query_string, request_bytes, send_bytes};
use super::process::{AGENT_PASSWORD, Process};

const DEFAULT_DESCRIPTION: &str = "It is on fire";

pub const PASSWORD: &str = "customer-password-123";
pub const SIGN_UP_PATH: &str = "/v1/accounts";
pub const SIGN_IN_PATH: &str = "/v1/sessions";
pub const TICKETS_PATH: &str = "/v1/tickets";

pub fn sign_up(address: SocketAddr, body: &Value) -> Response {
    post_json(address, SIGN_UP_PATH, body).expect("sign up over HTTP")
}

pub fn sign_up_customer(address: SocketAddr) -> (String, String) {
    let email = format!("member-{}@example.com", Uuid::now_v7().simple());
    let response = sign_up(address, &json!({"email": email, "password": PASSWORD}));
    assert_eq!(response.status(), 201, "sign up of {email}");
    let id = response.json()["id"]
        .as_str()
        .expect("the sign up body has an id")
        .to_owned();
    (email, id)
}

pub fn sign_in(address: SocketAddr, email: &str, password: &str) -> Response {
    let credentials = json!({"email": email, "password": password});
    post_json(address, SIGN_IN_PATH, &credentials).expect("sign in over HTTP")
}

pub fn customer_token(address: SocketAddr, email: &str) -> String {
    issued_token(&sign_in(address, email, PASSWORD))
}

pub fn agent_token(process: &Process) -> String {
    issued_token(&sign_in(
        process.address(),
        process.agent_email(),
        AGENT_PASSWORD,
    ))
}

pub fn issued_token(response: &Response) -> String {
    response.json()["token"]
        .as_str()
        .expect("the sign in body has a token")
        .to_owned()
}

pub fn get_with_authorization(address: SocketAddr, path: &str, authorization: &[u8]) -> Response {
    send_bytes(
        address,
        &request_bytes("GET", path, &[("Authorization", authorization)], &[]),
    )
    .expect("get over HTTP")
}

pub fn get_with_token(address: SocketAddr, path: &str, token: &str) -> Response {
    get_with_authorization(address, path, format!("Bearer {token}").as_bytes())
}

pub fn post_ticket(address: SocketAddr, authorization: Option<&str>, body: &Value) -> Response {
    let mut headers = vec![("Content-Type", "application/json".as_bytes())];
    if let Some(value) = authorization {
        headers.push(("Authorization", value.as_bytes()));
    }
    send_bytes(
        address,
        &request_bytes("POST", TICKETS_PATH, &headers, body.to_string().as_bytes()),
    )
    .expect("post a ticket over HTTP")
}

pub fn open_ticket_as(address: SocketAddr, token: &str, title: &str) -> Value {
    let body = json!({"title": title, "description": DEFAULT_DESCRIPTION});
    let response = post_ticket(address, Some(&format!("Bearer {token}")), &body);
    assert_eq!(response.status(), 201, "open of {title}");
    response.json()
}

pub fn list_tickets(address: SocketAddr, token: &str, query: &[(&str, &str)]) -> Response {
    let path = if query.is_empty() {
        TICKETS_PATH.to_owned()
    } else {
        format!("{TICKETS_PATH}?{}", query_string(query))
    };
    get_with_token(address, &path, token)
}

pub fn listed_tickets(address: SocketAddr, token: &str, query: &[(&str, &str)]) -> Value {
    let response = list_tickets(address, token, query);
    assert_eq!(response.status(), 200, "the listing with {query:?}");
    response.json()
}

pub fn ticket_id(ticket: &Value) -> String {
    ticket["id"]
        .as_str()
        .expect("the ticket has an id")
        .to_owned()
}

pub fn get_ticket(address: SocketAddr, token: &str, id: &str) -> Response {
    get_with_token(address, &format!("{TICKETS_PATH}/{id}"), token)
}

pub fn ticket_read(address: SocketAddr, token: &str, id: &str) -> Value {
    let response = get_ticket(address, token, id);
    assert_eq!(response.status(), 200, "the read of ticket {id}");
    response.json()
}

pub fn applied_change(address: SocketAddr, token: &str, ticket_id: &str, action: &str) -> Value {
    let response = ticket_action(address, token, ticket_id, action);
    assert_eq!(response.status(), 200, "the {action} of ticket {ticket_id}");
    response.json()
}

pub fn ticket_action(address: SocketAddr, token: &str, ticket_id: &str, action: &str) -> Response {
    let path = format!("{TICKETS_PATH}/{ticket_id}/{action}");
    let authorization = format!("Bearer {token}");
    send_bytes(
        address,
        &request_bytes(
            "POST",
            &path,
            &[("Authorization", authorization.as_bytes())],
            &[],
        ),
    )
    .expect("post a ticket action over HTTP")
}

pub fn add_comment(address: SocketAddr, token: &str, ticket_id: &str, body: &Value) -> Response {
    add_comment_raw(address, token, ticket_id, body.to_string().as_bytes())
}

pub fn add_comment_raw(address: SocketAddr, token: &str, ticket_id: &str, body: &[u8]) -> Response {
    let path = comments_path(ticket_id);
    let authorization = format!("Bearer {token}");
    send_bytes(
        address,
        &request_bytes(
            "POST",
            &path,
            &[
                ("Content-Type", "application/json".as_bytes()),
                ("Authorization", authorization.as_bytes()),
            ],
            body,
        ),
    )
    .expect("post a comment over HTTP")
}

pub fn list_comments(
    address: SocketAddr,
    token: &str,
    ticket_id: &str,
    query: &[(&str, &str)],
) -> Response {
    let path = if query.is_empty() {
        comments_path(ticket_id)
    } else {
        format!("{}?{}", comments_path(ticket_id), query_string(query))
    };
    get_with_token(address, &path, token)
}

pub fn listed_comments(
    address: SocketAddr,
    token: &str,
    ticket_id: &str,
    query: &[(&str, &str)],
) -> Value {
    let response = list_comments(address, token, ticket_id, query);
    assert_eq!(response.status(), 200, "the comment listing with {query:?}");
    response.json()
}

fn comments_path(ticket_id: &str) -> String {
    format!("{TICKETS_PATH}/{ticket_id}/comments")
}

pub fn item_ids(listing: &Value) -> Vec<String> {
    listing["items"]
        .as_array()
        .expect("the listing has an items array")
        .iter()
        .map(|item| item["id"].as_str().expect("the item has an id").to_owned())
        .collect()
}
