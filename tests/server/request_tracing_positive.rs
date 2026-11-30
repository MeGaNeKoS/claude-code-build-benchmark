use serde_json::{Value, json};
use uuid::Uuid;

use crate::harness::directory::TestDirectory;
use crate::harness::http::{request_bytes, send_bytes};
use crate::harness::process::Process;

const CUSTOMER_PASSWORD: &str = "customer-password-123";
const REQUEST_ID_HEADER: &str = "X-Request-Id";
const REQUEST_ID_BYTES: usize = 128;
const FIRST_VISIBLE_ASCII: u8 = 0x21;
const LAST_VISIBLE_ASCII: u8 = 0x7E;

fn visible_ascii() -> String {
    (FIRST_VISIBLE_ASCII..=LAST_VISIBLE_ASCII)
        .map(char::from)
        .collect()
}

fn full_length_request_id() -> String {
    (FIRST_VISIBLE_ASCII..=LAST_VISIBLE_ASCII)
        .map(char::from)
        .cycle()
        .take(REQUEST_ID_BYTES)
        .collect()
}

#[test]
fn an_acceptable_caller_request_id_comes_back() {
    let directory = TestDirectory::create("request-tracing-positive");
    let mut process = Process::spawn(&directory, &[]);
    process.wait_until_serving();
    let rows = [
        ("abc-123", "abc-123".to_owned()),
        ("every visible ASCII character", visible_ascii()),
        ("exactly 128 characters", full_length_request_id()),
    ];
    for (name, value) in rows {
        assert_request_id_comes_back(process.address(), name, &value);
    }
}

fn assert_request_id_comes_back(address: std::net::SocketAddr, name: &str, value: &str) {
    let email = format!("tracing-{}@example.com", Uuid::now_v7().simple());
    let body = json!({"email": email, "password": CUSTOMER_PASSWORD}).to_string();
    let created = send_bytes(
        address,
        &request_bytes(
            "POST",
            "/v1/accounts",
            &[
                (REQUEST_ID_HEADER, value.as_bytes()),
                ("Content-Type", b"application/json"),
            ],
            body.as_bytes(),
        ),
    )
    .expect("sign up over HTTP");
    assert_eq!(created.status(), 201, "{name}: sign up status");
    assert_eq!(
        created.header("x-request-id"),
        Some(value),
        "{name}: header on the sign up"
    );

    let not_found = send_bytes(
        address,
        &request_bytes(
            "GET",
            "/v1/no-such-path",
            &[(REQUEST_ID_HEADER, value.as_bytes())],
            &[],
        ),
    )
    .expect("request an unknown path over HTTP");
    assert_eq!(not_found.status(), 404, "{name}: not found status");
    assert_eq!(
        not_found.header("x-request-id"),
        Some(value),
        "{name}: header on the 404"
    );
    assert_eq!(
        not_found.json()["request_id"],
        json!(value),
        "{name}: request_id in the 404 body"
    );
}

#[test]
fn each_request_writes_one_log_line() {
    let directory = TestDirectory::create("request-tracing-log");
    let mut process = Process::spawn(&directory, &[]);
    process.wait_until_serving();
    let unauthorized_id = Uuid::now_v7().to_string();
    let created_id = Uuid::now_v7().to_string();
    let not_found_id = Uuid::now_v7().to_string();
    let email = format!("logged-{}@example.com", Uuid::now_v7().simple());
    let body = json!({"email": email, "password": CUSTOMER_PASSWORD}).to_string();

    let unauthorized = send_bytes(
        process.address(),
        &request_bytes(
            "GET",
            "/v1/tickets",
            &[(REQUEST_ID_HEADER, unauthorized_id.as_bytes())],
            &[],
        ),
    )
    .expect("list tickets without a token");
    assert_eq!(unauthorized.status(), 401);
    let created = send_bytes(
        process.address(),
        &request_bytes(
            "POST",
            "/v1/accounts",
            &[
                (REQUEST_ID_HEADER, created_id.as_bytes()),
                ("Content-Type", b"application/json"),
            ],
            body.as_bytes(),
        ),
    )
    .expect("sign up over HTTP");
    assert_eq!(created.status(), 201);
    let not_found = send_bytes(
        process.address(),
        &request_bytes(
            "GET",
            "/v1/no-such-path",
            &[(REQUEST_ID_HEADER, not_found_id.as_bytes())],
            &[],
        ),
    )
    .expect("request an unknown path over HTTP");
    assert_eq!(not_found.status(), 404);

    let expected = [
        (
            &unauthorized_id,
            "GET",
            "/v1/tickets",
            unauthorized.status(),
        ),
        (&created_id, "POST", "/v1/accounts", created.status()),
        (&not_found_id, "GET", "/v1/no-such-path", not_found.status()),
    ];
    for (request_id, _, _, _) in &expected {
        process.wait_for_stdout_line(|line| line.contains(request_id.as_str()));
    }
    let finished: Vec<Value> = process
        .stdout_lines()
        .iter()
        .filter_map(|line| serde_json::from_str::<Value>(line).ok())
        .filter(|line| line["fields"]["message"] == "request finished")
        .collect();
    for (request_id, method, path, status) in expected {
        let matching: Vec<&Value> = finished
            .iter()
            .filter(|line| line["span"]["request_id"] == json!(request_id))
            .collect();
        assert_eq!(
            matching.len(),
            1,
            "request {request_id}: finished lines; stdout: {:?}",
            process.stdout_lines()
        );
        let line = matching[0];
        assert_eq!(
            line["span"]["method"],
            json!(method),
            "request {request_id}: method"
        );
        assert_eq!(
            line["span"]["path"],
            json!(path),
            "request {request_id}: path"
        );
        assert_eq!(
            line["fields"]["status"],
            json!(status),
            "request {request_id}: status"
        );
        assert!(
            line["fields"]["latency_ms"].is_number(),
            "request {request_id}: latency_ms is not a number"
        );
    }
}
