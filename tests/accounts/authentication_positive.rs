use crate::harness::directory::TestDirectory;
use crate::harness::process::{AGENT_PASSWORD, Process};
use crate::support::{PASSWORD, get_with_authorization, issued_token, sign_in, sign_up_customer};

const TICKETS_PATH: &str = "/v1/tickets";

#[tokio::test]
async fn a_signed_in_token_is_accepted() {
    let directory = TestDirectory::create("accounts-authentication-accepted");
    let mut process = Process::spawn(&directory, &[]);
    process.wait_until_serving();
    let (customer, _) = sign_up_customer(process.address());
    let customer_token = issued_token(&sign_in(process.address(), &customer, PASSWORD));
    let agent_token = issued_token(&sign_in(
        process.address(),
        process.agent_email(),
        AGENT_PASSWORD,
    ));

    let rows = [
        ("customer with Bearer", format!("Bearer {customer_token}")),
        ("agent with Bearer", format!("Bearer {agent_token}")),
        (
            "customer with a lower case scheme",
            format!("bearer {customer_token}"),
        ),
    ];
    for (label, authorization) in rows {
        let response =
            get_with_authorization(process.address(), TICKETS_PATH, authorization.as_bytes());
        assert_eq!(response.status(), 200, "{label} on GET /v1/tickets");
        assert!(
            response.json()["items"].is_array(),
            "{label}: the body has no items array"
        );
    }
}
