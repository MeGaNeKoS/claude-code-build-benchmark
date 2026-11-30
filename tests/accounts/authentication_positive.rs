use crate::harness::caller::{
    TICKETS_PATH, agent_token, customer_token, get_with_authorization, sign_up_customer,
};
use crate::harness::directory::TestDirectory;
use crate::harness::process::Process;

#[tokio::test]
async fn a_signed_in_token_is_accepted() {
    let directory = TestDirectory::create("accounts-authentication-accepted");
    let mut process = Process::spawn(&directory, &[]);
    process.wait_until_serving();
    let (customer, _) = sign_up_customer(process.address());
    let customer_token = customer_token(process.address(), &customer);
    let agent_token = agent_token(&process);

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
