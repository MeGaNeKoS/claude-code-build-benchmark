use std::net::SocketAddr;

use serde_json::json;
use uuid::Uuid;

use crate::harness::directory::TestDirectory;
use crate::harness::http::{request_bytes, send_bytes};
use crate::harness::process::Process;

const CUSTOMER_PASSWORD: &str = "customer-password-123";
const REQUEST_ID_HEADER: &str = "X-Request-Id";

struct RefusedRequestId {
    name: &'static str,
    headers: Vec<Vec<u8>>,
}

#[test]
fn an_unacceptable_request_id_is_replaced() {
    let directory = TestDirectory::create("request-tracing-negative");
    let mut process = Process::spawn(&directory, &[]);
    process.wait_until_serving();
    let rows = [
        RefusedRequestId {
            name: "empty value",
            headers: vec![Vec::new()],
        },
        RefusedRequestId {
            name: "129 characters",
            headers: vec![vec![b'a'; 129]],
        },
        RefusedRequestId {
            name: "value holding a space",
            headers: vec![b"abc def".to_vec()],
        },
        RefusedRequestId {
            name: "value holding the byte 0x80",
            headers: vec![vec![b'a', 0x80, b'b']],
        },
        RefusedRequestId {
            name: "two acceptable headers",
            headers: vec![b"abc".to_vec(), b"def".to_vec()],
        },
    ];
    for row in rows {
        assert_request_id_is_replaced(process.address(), &row);
    }
}

fn assert_request_id_is_replaced(address: SocketAddr, row: &RefusedRequestId) {
    let name = row.name;
    let headers: Vec<(&str, &[u8])> = row
        .headers
        .iter()
        .map(|value| (REQUEST_ID_HEADER, value.as_slice()))
        .collect();
    let email = format!("refused-{}@example.com", Uuid::now_v7().simple());
    let body = json!({"email": email, "password": CUSTOMER_PASSWORD}).to_string();
    let mut created_request = headers.clone();
    created_request.push(("Content-Type", b"application/json"));
    let created = send_bytes(
        address,
        &request_bytes("POST", "/v1/accounts", &created_request, body.as_bytes()),
    )
    .expect("sign up over HTTP");
    assert_eq!(created.status(), 201, "{name}: sign up status");

    let issued = created
        .header("x-request-id")
        .unwrap_or_else(|| panic!("{name}: the sign up has no X-Request-Id header"));
    let issued_id = Uuid::parse_str(issued)
        .unwrap_or_else(|error| panic!("{name}: `{issued}` is not a UUID: {error}"));
    assert!(
        row.headers
            .iter()
            .all(|sent| sent.as_slice() != issued.as_bytes()),
        "{name}: the caller's value came back"
    );
    assert!(!issued_id.is_nil(), "{name}: the issued id is nil");

    let not_found = send_bytes(
        address,
        &request_bytes("GET", "/v1/no-such-path", &headers, &[]),
    )
    .expect("request an unknown path over HTTP");
    assert_eq!(not_found.status(), 404, "{name}: not found status");
    assert_eq!(
        not_found.json()["request_id"],
        json!(
            not_found
                .header("x-request-id")
                .expect("the 404 has a header")
        ),
        "{name}: request_id in the 404 body"
    );
}
