use std::net::SocketAddr;

use serde_json::{Value, json};

use crate::harness::caller::{
    add_comment, agent_token, customer_token, listed_comments, open_ticket_as, sign_up_customer,
    ticket_action, ticket_id, ticket_read,
};
use crate::harness::concurrent::{Call, REPETITIONS, send_at_once};
use crate::harness::directory::TestDirectory;
use crate::harness::process::Process;
use crate::harness::records::account_ids_with_role;
use crate::window_setup::{Parties, REOPEN_ACTION, TAKE_ACTION, resolved_ticket};

const AGENT_ROLE: &str = "agent";
const AUTHORS: [&str; 2] = ["opener", "agent"];
const COMMENTS_PER_AUTHOR: usize = 5;
const COMMENT_LIMIT: &str = "100";
const TRANSITION_REFUSED_CODE: &str = "ticket_transition_refused";

fn comment_bodies(repetition: usize) -> Vec<String> {
    AUTHORS
        .iter()
        .flat_map(|author| {
            (0..COMMENTS_PER_AUTHOR).map(move |number| format!("{author} {repetition}-{number}"))
        })
        .collect()
}

fn comment_calls<'a>(
    address: SocketAddr,
    opener: &'a str,
    agent: &'a str,
    id: &'a str,
    bodies: &[String],
) -> Vec<Call<'a>> {
    bodies
        .iter()
        .enumerate()
        .map(|(index, body)| {
            let token = if index < COMMENTS_PER_AUTHOR {
                opener
            } else {
                agent
            };
            let body = body.clone();
            Box::new(move || add_comment(address, token, id, &json!({"body": body}))) as Call<'a>
        })
        .collect()
}

fn listed_pairs(listing: &Value) -> Vec<(String, String)> {
    listing["items"]
        .as_array()
        .expect("the listing has an items array")
        .iter()
        .map(|item| {
            (
                item["id"].as_str().expect("the item has an id").to_owned(),
                item["body"]
                    .as_str()
                    .expect("the item has a body")
                    .to_owned(),
            )
        })
        .collect()
}

fn assert_comments_landed(parties: &Parties, id: &str, bodies: &[String], responses: &[Value]) {
    let mut posted: Vec<(String, String)> = responses
        .iter()
        .zip(bodies)
        .map(|(comment, body)| {
            (
                comment["id"]
                    .as_str()
                    .expect("the comment has an id")
                    .to_owned(),
                body.clone(),
            )
        })
        .collect();
    let mut listed = listed_pairs(&listed_comments(
        parties.address,
        parties.opener,
        id,
        &[("limit", COMMENT_LIMIT)],
    ));
    posted.sort();
    listed.sort();
    assert_eq!(listed, posted, "the comments listed for {id}");
}

#[tokio::test]
async fn concurrent_comments_all_land() {
    let directory = TestDirectory::create("tickets-concurrent-comments");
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

    for repetition in 0..REPETITIONS {
        let id = ticket_id(&open_ticket_as(address, &opener, "Busy thread"));
        let bodies = comment_bodies(repetition);
        let responses = send_at_once(comment_calls(address, &opener, &agent, &id, &bodies));
        let mut created = Vec::new();
        for response in &responses {
            assert_eq!(response.status(), 201, "a concurrent comment on {id}");
            created.push(response.json());
        }
        assert_comments_landed(&parties, &id, &bodies, &created);
    }
}

#[tokio::test]
async fn a_reopen_racing_a_take_leaves_a_consistent_ticket() {
    let directory = TestDirectory::create("tickets-concurrent-reopen-take");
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
    let agent_id = account_ids_with_role(&directory.database_path(), AGENT_ROLE).await[0].clone();

    let mut take_won = 0;
    let mut take_refused = 0;
    for _ in 0..REPETITIONS {
        let id = resolved_ticket(&parties, "Reopen race");
        let reopen: Call<'_> = Box::new(|| ticket_action(address, &opener, &id, REOPEN_ACTION));
        let take: Call<'_> = Box::new(|| ticket_action(address, &agent, &id, TAKE_ACTION));
        let responses = send_at_once(vec![reopen, take]);

        assert_eq!(responses[0].status(), 200, "the reopen on {id}");
        let reopened = responses[0].json();
        let read = ticket_read(address, &opener, &id);
        match responses[1].status() {
            409 => {
                assert_eq!(
                    responses[1].json()["code"],
                    json!(TRANSITION_REFUSED_CODE),
                    "the refused take on {id}"
                );
                assert_eq!(read, reopened, "the ticket after a refused take");
                assert_eq!(read["status"], json!("open"), "the refused take's status");
                assert_eq!(
                    read["assigned_to"],
                    json!(null),
                    "the refused take's assignee"
                );
                assert_eq!(
                    read["resolved_at"],
                    json!(null),
                    "the refused take's resolved_at"
                );
                take_refused += 1;
            }
            200 => {
                let taken = responses[1].json();
                assert_eq!(read, taken, "the ticket after a take that landed");
                assert_eq!(read["status"], json!("in_progress"), "the taken status");
                assert_eq!(read["assigned_to"], json!(agent_id), "the taken assignee");
                assert_eq!(read["resolved_at"], json!(null), "the taken resolved_at");
                take_won += 1;
            }
            other => panic!("the take on {id} answered {other}"),
        }
    }
    eprintln!("reopen racing take: {take_won} takes landed, {take_refused} takes refused");
}
