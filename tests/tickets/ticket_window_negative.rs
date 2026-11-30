use serde_json::json;
use time::Duration;

use crate::harness::caller::{
    agent_token, customer_token, item_ids, listed_comments, sign_up_customer, ticket_read,
};
use crate::harness::directory::TestDirectory;
use crate::harness::process::Process;
use crate::harness::values::{rfc3339, whole_second_before_now};
use crate::window_setup::{
    Parties, assert_every_change_refused, date_resolution, ended_text, resolved_ticket,
    start_after_stopping,
};

#[tokio::test]
async fn a_resolved_ticket_past_its_7_days_refuses_every_change() {
    let directory = TestDirectory::create("tickets-window-expired");
    let mut process = Process::spawn(&directory, &[]);
    process.wait_until_serving();
    let address = process.address();
    let (email, _) = sign_up_customer(address);
    let opener = customer_token(address, &email);
    let agent = agent_token(&process);
    let parties = Parties {
        address,
        opener: &opener,
        agent: &agent,
    };
    let id = resolved_ticket(&parties, "Past the window");
    let resolved_at = whole_second_before_now(Duration::days(8));
    date_resolution(&directory, &id, resolved_at).await;

    assert_every_change_refused(&parties, &id, &ended_text(resolved_at));

    let after = ticket_read(address, &opener, &id);
    assert_eq!(
        after["status"],
        json!("resolved"),
        "the status after the rows"
    );
    assert_eq!(
        after["resolved_at"],
        json!(rfc3339(resolved_at)),
        "the resolved_at after the rows"
    );
    assert_eq!(
        after["closed_at"],
        json!(null),
        "the closed_at after the rows"
    );
    assert_eq!(
        after["updated_at"],
        json!(rfc3339(resolved_at)),
        "the updated_at after the rows"
    );
    let comments = listed_comments(address, &opener, &id, &[]);
    assert_eq!(item_ids(&comments).len(), 1, "the comments after the rows");
}

#[tokio::test]
async fn a_closed_ticket_refuses_every_change() {
    let directory = TestDirectory::create("tickets-window-closed");
    let mut first = Process::spawn(&directory, &[]);
    first.wait_until_serving();
    let (email, _) = sign_up_customer(first.address());
    let first_opener = customer_token(first.address(), &email);
    let first_agent = agent_token(&first);
    let id = resolved_ticket(
        &Parties {
            address: first.address(),
            opener: &first_opener,
            agent: &first_agent,
        },
        "Closed by the start",
    );
    let resolved_at = whole_second_before_now(Duration::days(8));
    date_resolution(&directory, &id, resolved_at).await;

    let second = start_after_stopping(&mut first, &directory);
    let opener = customer_token(second.address(), &email);
    let agent = agent_token(&second);
    let parties = Parties {
        address: second.address(),
        opener: &opener,
        agent: &agent,
    };
    assert_eq!(
        ticket_read(second.address(), &opener, &id)["status"],
        json!("closed"),
        "the start closed the ticket"
    );

    assert_every_change_refused(&parties, &id, &ended_text(resolved_at));
}
