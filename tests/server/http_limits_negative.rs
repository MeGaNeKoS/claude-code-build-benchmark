use std::io::{ErrorKind, Read, Write};
use std::net::TcpStream;
use std::time::{Duration, Instant};

use serde_json::{Value, json};
use uuid::Uuid;

use crate::harness::directory::TestDirectory;
use crate::harness::http::{
    REQUEST_BODY_LIMIT_BYTES, Request, Response, json_object_of_size, send,
};
use crate::harness::process::Process;

const PROBLEM_CONTENT_TYPE: &str = "application/problem+json";
const PROBLEM_KEYS: [&str; 8] = [
    "code",
    "detail",
    "errors",
    "instance",
    "request_id",
    "status",
    "title",
    "type",
];
const HEADER_CUT_EARLIEST: Duration = Duration::from_secs(9);
const HEADER_CUT_LIMIT: Duration = Duration::from_secs(20);
const OVERSIZED_BODY_BYTES: usize = REQUEST_BODY_LIMIT_BYTES + 1;
const CUSTOMER_PASSWORD: &str = "customer-password-123";

struct ProblemCase {
    name: &'static str,
    method: &'static str,
    path: &'static str,
    content_type: Option<&'static str>,
    body: Vec<u8>,
    status: u16,
    code: &'static str,
}

#[test]
fn unknown_path_wrong_method_and_oversized_body_answer_problem_responses() {
    let directory = TestDirectory::create("http-limits-negative");
    let mut process = Process::spawn(&directory, &[]);
    process.wait_until_serving();
    let email = format!("oversized-{}@example.com", Uuid::now_v7().simple());
    let cases = [
        ProblemCase {
            name: "unknown path",
            method: "GET",
            path: "/v1/no-such-path",
            content_type: None,
            body: Vec::new(),
            status: 404,
            code: "not_found",
        },
        ProblemCase {
            name: "wrong method",
            method: "DELETE",
            path: "/v1/accounts",
            content_type: None,
            body: Vec::new(),
            status: 405,
            code: "method_not_allowed",
        },
        ProblemCase {
            name: "body over 64 KiB",
            method: "POST",
            path: "/v1/accounts",
            content_type: Some("application/json"),
            body: json_object_of_size(
                &json!({"email": email, "password": CUSTOMER_PASSWORD}),
                OVERSIZED_BODY_BYTES,
            ),
            status: 413,
            code: "payload_too_large",
        },
    ];
    for case in &cases {
        let response = send(
            process.address(),
            &Request {
                method: case.method,
                path: case.path,
                content_type: case.content_type,
                body: &case.body,
            },
        )
        .expect("send the request over HTTP");
        assert_problem_response(case, &response);
    }
}

fn assert_problem_response(case: &ProblemCase, response: &Response) {
    let name = case.name;
    assert_eq!(response.status(), case.status, "{name}: status");
    assert_eq!(
        response.header("content-type"),
        Some(PROBLEM_CONTENT_TYPE),
        "{name}: content type"
    );
    let body = response.json();
    assert_eq!(
        sorted_keys(&body),
        sorted(&PROBLEM_KEYS),
        "{name}: body keys"
    );
    assert_eq!(body["status"], json!(case.status), "{name}: status field");
    assert_eq!(body["code"], json!(case.code), "{name}: code");
    assert_eq!(body["errors"], json!([]), "{name}: errors");
    assert_eq!(
        body["request_id"].as_str(),
        response.header("x-request-id"),
        "{name}: request_id against the X-Request-Id header"
    );
}

fn sorted_keys(body: &Value) -> Vec<&str> {
    let mut keys: Vec<&str> = body
        .as_object()
        .expect("the problem body is an object")
        .keys()
        .map(String::as_str)
        .collect();
    keys.sort_unstable();
    keys
}

fn sorted(keys: &[&'static str]) -> Vec<&'static str> {
    let mut sorted = keys.to_vec();
    sorted.sort_unstable();
    sorted
}

#[test]
#[ignore = "slow by design: waits out the 10 second header read timeout"]
fn an_unfinished_header_block_is_cut_after_10_seconds() {
    let directory = TestDirectory::create("http-limits-header-timeout");
    let mut process = Process::spawn(&directory, &[]);
    process.wait_until_serving();
    let mut stalled = TcpStream::connect(process.address()).expect("open the stalled connection");
    stalled
        .set_read_timeout(Some(HEADER_CUT_LIMIT))
        .expect("set the read limit");
    stalled
        .write_all(b"GET /v1/tickets HTTP/1.1\r\nHost: test\r\n")
        .expect("send the unfinished header block");

    let sent = Instant::now();
    let mut received = Vec::new();
    let closed = match stalled.read_to_end(&mut received) {
        Ok(_) => received.is_empty(),
        Err(error) => matches!(
            error.kind(),
            ErrorKind::ConnectionReset | ErrorKind::ConnectionAborted
        ),
    };
    let cut_after = sent.elapsed();

    assert!(
        closed,
        "the unfinished header block was not closed; received {} bytes",
        received.len()
    );
    assert!(
        cut_after >= HEADER_CUT_EARLIEST && cut_after <= HEADER_CUT_LIMIT,
        "the header block was cut after {cut_after:?}, outside 9 s to 20 s"
    );

    let answered = send(
        process.address(),
        &Request {
            method: "GET",
            path: "/v1/no-such-path",
            content_type: None,
            body: &[],
        },
    )
    .expect("send a complete request on a second connection");
    assert_eq!(
        answered.status(),
        404,
        "the second connection was not served"
    );
}
