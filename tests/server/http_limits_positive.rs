use serde_json::json;
use uuid::Uuid;

use crate::harness::directory::TestDirectory;
use crate::harness::http::{REQUEST_BODY_LIMIT_BYTES, Request, json_object_of_size, send};
use crate::harness::process::Process;

const CUSTOMER_PASSWORD: &str = "customer-password-123";

#[test]
fn a_body_of_exactly_64_kib_is_accepted() {
    let directory = TestDirectory::create("http-limits-positive");
    let mut process = Process::spawn(&directory, &[]);
    process.wait_until_serving();
    let email = format!("padded-{}@example.com", Uuid::now_v7().simple());
    let body = json_object_of_size(
        &json!({"email": email, "password": CUSTOMER_PASSWORD}),
        REQUEST_BODY_LIMIT_BYTES,
    );

    let response = send(
        process.address(),
        &Request {
            method: "POST",
            path: "/v1/accounts",
            content_type: Some("application/json"),
            body: &body,
        },
    )
    .expect("sign up over HTTP");

    assert_eq!(response.status(), 201, "a 64 KiB body was refused");
}
