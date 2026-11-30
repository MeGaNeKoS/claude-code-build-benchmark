use std::net::SocketAddr;

use serde_json::{Value, json};
use uuid::Uuid;

use super::http::{Response, post_json, request_bytes, send_bytes};
use super::process::{AGENT_PASSWORD, Process};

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
