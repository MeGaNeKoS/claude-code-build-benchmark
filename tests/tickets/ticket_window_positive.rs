use std::thread::sleep;
use std::time::{Duration as WaitDuration, Instant};

use serde_json::{Value, json};
use time::Duration;

use crate::harness::caller::{
    add_comment, agent_token, applied_change, customer_token, item_ids, listed_comments,
    listed_tickets, open_ticket_as, sign_up_customer, ticket_id, ticket_read,
};
use crate::harness::directory::TestDirectory;
use crate::harness::process::Process;
use crate::harness::values::{rfc3339, whole_second_before_now};
use crate::window_setup::{
    CLOSE_PASS_MARKER, Parties, REOPEN_ACTION, TAKE_ACTION, assert_every_change_refused,
    date_resolution, ended_text, resolved_ticket, start_after_stopping,
};

const CLOSE_WAIT_LIMIT: WaitDuration = WaitDuration::from_secs(70);
const READ_INTERVAL: WaitDuration = WaitDuration::from_millis(500);

fn listed_status(listing: &Value, id: &str) -> Value {
    listing["items"]
        .as_array()
        .expect("the listing has an items array")
        .iter()
        .find(|item| item["id"] == json!(id))
        .expect("the listing holds the ticket")["status"]
        .clone()
}

fn wait_until_closed(parties: &Parties, id: &str) -> Value {
    let deadline = Instant::now() + CLOSE_WAIT_LIMIT;
    loop {
        let body = ticket_read(parties.address, parties.opener, id);
        if body["status"] == json!("closed") {
            return body;
        }
        assert!(
            Instant::now() < deadline,
            "the ticket did not close within {CLOSE_WAIT_LIMIT:?}; last read: {body}"
        );
        sleep(READ_INTERVAL);
    }
}

#[tokio::test]
async fn a_ticket_inside_its_7_days_accepts_a_comment_and_a_reopen() {
    let directory = TestDirectory::create("tickets-window-inside");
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
    let commented = resolved_ticket(&parties, "Commented");
    let reopened = resolved_ticket(&parties, "Reopened");
    let resolved_at = whole_second_before_now(Duration::days(6) + Duration::hours(23));
    date_resolution(&directory, &commented, resolved_at).await;
    date_resolution(&directory, &reopened, resolved_at).await;

    let opener_comment = add_comment(address, &opener, &commented, &json!({"body": "Any news?"}));
    assert_eq!(opener_comment.status(), 201, "the opener's comment");
    let agent_comment = add_comment(address, &agent, &commented, &json!({"body": "On it."}));
    assert_eq!(agent_comment.status(), 201, "the agent's comment");
    let still_resolved = ticket_read(address, &opener, &commented);
    assert_eq!(still_resolved["status"], json!("resolved"), "the status");
    assert_eq!(
        still_resolved["resolved_at"],
        json!(rfc3339(resolved_at)),
        "the resolved_at"
    );

    let reopened_body = applied_change(address, &opener, &reopened, REOPEN_ACTION);
    assert_eq!(
        reopened_body["status"],
        json!("open"),
        "the reopened status"
    );
    assert_eq!(
        reopened_body["assigned_to"],
        json!(null),
        "the reopened assignee"
    );
    assert_eq!(
        reopened_body["resolved_at"],
        json!(null),
        "the reopened resolved_at"
    );
}

#[tokio::test]
async fn a_start_closes_the_tickets_past_their_7_days() {
    let directory = TestDirectory::create("tickets-window-start");
    let mut first = Process::spawn(&directory, &[]);
    first.wait_until_serving();
    let address = first.address();
    let (email, _) = sign_up_customer(address);
    let opener = customer_token(address, &email);
    let agent = agent_token(&first);
    let parties = Parties {
        address,
        opener: &opener,
        agent: &agent,
    };
    let expired = resolved_ticket(&parties, "Expired");
    let within = resolved_ticket(&parties, "Within the window");
    let open = ticket_id(&open_ticket_as(address, &opener, "Still open"));
    let in_progress = ticket_id(&open_ticket_as(address, &opener, "Being worked"));
    applied_change(address, &agent, &in_progress, TAKE_ACTION);
    let expired_at = whole_second_before_now(Duration::days(8));
    date_resolution(&directory, &expired, expired_at).await;
    date_resolution(
        &directory,
        &within,
        whole_second_before_now(Duration::days(6)),
    )
    .await;
    let open_before = ticket_read(address, &opener, &open);
    let in_progress_before = ticket_read(address, &opener, &in_progress);

    let second = start_after_stopping(&mut first, &directory);
    let address = second.address();
    let opener = customer_token(address, &email);
    let agent = agent_token(&second);
    let parties = Parties {
        address,
        opener: &opener,
        agent: &agent,
    };

    let closed = ticket_read(address, &opener, &expired);
    assert_eq!(
        closed["status"],
        json!("closed"),
        "the expired ticket's status"
    );
    assert_eq!(
        closed["closed_at"],
        json!(ended_text(expired_at)),
        "the expired ticket's closed_at"
    );
    assert_eq!(
        closed["resolved_at"],
        json!(rfc3339(expired_at)),
        "the expired ticket's resolved_at"
    );
    let kept = ticket_read(address, &opener, &within);
    assert_eq!(
        kept["status"],
        json!("resolved"),
        "the 6 day ticket's status"
    );
    assert_eq!(
        kept["closed_at"],
        json!(null),
        "the 6 day ticket's closed_at"
    );
    assert_eq!(
        ticket_read(address, &opener, &open),
        open_before,
        "the open ticket"
    );
    assert_eq!(
        ticket_read(address, &opener, &in_progress),
        in_progress_before,
        "the in_progress ticket"
    );

    for token in [&opener, &agent] {
        let listing = listed_tickets(address, token, &[]);
        assert_eq!(
            listed_status(&listing, &expired),
            json!("closed"),
            "the closed ticket in a listing"
        );
        assert_eq!(
            ticket_read(address, token, &expired)["status"],
            json!("closed"),
            "the closed ticket's read"
        );
        let comments = listed_comments(address, token, &expired, &[]);
        assert_eq!(item_ids(&comments).len(), 1, "the closed ticket's comments");
    }
    assert_every_change_refused(&parties, &expired, &ended_text(expired_at));
}

#[tokio::test]
async fn a_second_start_leaves_closed_tickets_as_they_were() {
    let directory = TestDirectory::create("tickets-window-second-start");
    let mut first = Process::spawn(&directory, &[]);
    first.wait_until_serving();
    let (email, _) = sign_up_customer(first.address());
    let first_opener = customer_token(first.address(), &email);
    let first_agent = agent_token(&first);
    let expired = resolved_ticket(
        &Parties {
            address: first.address(),
            opener: &first_opener,
            agent: &first_agent,
        },
        "Closed first",
    );
    date_resolution(
        &directory,
        &expired,
        whole_second_before_now(Duration::days(8)),
    )
    .await;

    let mut second = start_after_stopping(&mut first, &directory);
    let opener = customer_token(second.address(), &email);
    let agent = agent_token(&second);
    let closed_before = ticket_read(second.address(), &opener, &expired);
    assert_eq!(
        closed_before["status"],
        json!("closed"),
        "the first start closed it"
    );
    let later = resolved_ticket(
        &Parties {
            address: second.address(),
            opener: &opener,
            agent: &agent,
        },
        "Dated later",
    );
    date_resolution(
        &directory,
        &later,
        whole_second_before_now(Duration::days(9)),
    )
    .await;

    let third = start_after_stopping(&mut second, &directory);
    let opener = customer_token(third.address(), &email);
    assert_eq!(
        ticket_read(third.address(), &opener, &later)["status"],
        json!("closed"),
        "the second start closed the later ticket"
    );
    assert_eq!(
        ticket_read(third.address(), &opener, &expired),
        closed_before,
        "the closed ticket after the second start"
    );
}

#[tokio::test]
#[ignore = "slow by design: waits for the 60 second close tick to reach a running process"]
async fn a_running_process_closes_a_ticket_within_70_seconds() {
    let directory = TestDirectory::create("tickets-window-tick");
    let mut process = Process::spawn(&directory, &[("RUST_LOG", Some("debug"))]);
    process.wait_for_stdout_line(|line| line.contains(CLOSE_PASS_MARKER));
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
    let id = resolved_ticket(&parties, "Dated while running");
    let resolved_at = whole_second_before_now(Duration::days(8));
    date_resolution(&directory, &id, resolved_at).await;

    let closed = wait_until_closed(&parties, &id);
    assert_eq!(
        closed["closed_at"],
        json!(ended_text(resolved_at)),
        "the closed_at"
    );
    assert_eq!(
        closed["resolved_at"],
        json!(rfc3339(resolved_at)),
        "the resolved_at"
    );
}
