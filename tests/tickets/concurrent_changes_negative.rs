use serde_json::json;

use crate::harness::caller::{
    agent_token, applied_change, customer_token, open_ticket_as, sign_up_customer, ticket_action,
    ticket_id, ticket_read,
};
use crate::harness::concurrent::{Call, REPETITIONS, send_at_once};
use crate::harness::directory::TestDirectory;
use crate::harness::http::Response;
use crate::harness::process::Process;
use crate::window_setup::{Parties, REOPEN_ACTION, RESOLVE_ACTION, TAKE_ACTION};

const TRANSITION_REFUSED_CODE: &str = "ticket_transition_refused";
const RACED_DETAIL: &str = "the ticket changed while this request ran; read it again";

struct Change {
    label: &'static str,
    reaches: &'static [&'static str],
    action: &'static str,
    by_agent: bool,
    winner_status: &'static str,
    wrong_status_detail: &'static str,
}

const CHANGES: [Change; 3] = [
    Change {
        label: "take",
        reaches: &[],
        action: TAKE_ACTION,
        by_agent: true,
        winner_status: "in_progress",
        wrong_status_detail: "ticket is in_progress; only an open ticket can be taken",
    },
    Change {
        label: "resolve",
        reaches: &[TAKE_ACTION],
        action: RESOLVE_ACTION,
        by_agent: true,
        winner_status: "resolved",
        wrong_status_detail: "ticket is resolved; only an in_progress ticket can be resolved",
    },
    Change {
        label: "reopen",
        reaches: &[TAKE_ACTION, RESOLVE_ACTION],
        action: REOPEN_ACTION,
        by_agent: false,
        winner_status: "open",
        wrong_status_detail: "ticket is open; only a resolved ticket can be reopened",
    },
];

fn ticket_in_state(parties: &Parties, reaches: &[&str]) -> String {
    let id = ticket_id(&open_ticket_as(
        parties.address,
        parties.opener,
        "Contested",
    ));
    for action in reaches {
        applied_change(parties.address, parties.agent, &id, action);
    }
    id
}

#[tokio::test]
async fn two_identical_changes_at_once_one_wins_and_one_is_refused() {
    let directory = TestDirectory::create("tickets-concurrent-identical");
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

    for change in &CHANGES {
        let token = if change.by_agent { &agent } else { &opener };
        let mut wrong_status_refusals = 0;
        let mut raced_refusals = 0;
        for _ in 0..REPETITIONS {
            let id = ticket_in_state(&parties, change.reaches);
            let first: Call<'_> = Box::new(|| ticket_action(address, token, &id, change.action));
            let second: Call<'_> = Box::new(|| ticket_action(address, token, &id, change.action));
            let responses = send_at_once(vec![first, second]);

            let winner_index = winner_index(&responses, change.label, &id);
            let winner: &Response = &responses[winner_index];
            let loser: &Response = &responses[1 - winner_index];
            assert_eq!(loser.status(), 409, "the loser of {} on {id}", change.label);
            let refusal = loser.json();
            assert_eq!(
                refusal["code"],
                json!(TRANSITION_REFUSED_CODE),
                "the loser's code for {}",
                change.label
            );
            match refusal["detail"].as_str() {
                Some(detail) if detail == change.wrong_status_detail => wrong_status_refusals += 1,
                Some(RACED_DETAIL) => raced_refusals += 1,
                other => panic!("the loser of {} on {id} gave {other:?}", change.label),
            }

            let read = ticket_read(address, &opener, &id);
            assert_eq!(
                read,
                winner.json(),
                "the {} ticket against the winner's body",
                change.label
            );
            assert_eq!(
                read["status"],
                json!(change.winner_status),
                "the {} winner's status",
                change.label
            );
        }
        eprintln!(
            "{}: {wrong_status_refusals} refused on the winner's state, {raced_refusals} refused as raced",
            change.label
        );
    }
}

fn winner_index(responses: &[Response], label: &str, id: &str) -> usize {
    let statuses: Vec<u16> = responses.iter().map(Response::status).collect();
    let winners: Vec<usize> = statuses
        .iter()
        .enumerate()
        .filter(|(_, status)| **status == 200)
        .map(|(index, _)| index)
        .collect();
    assert_eq!(
        winners.len(),
        1,
        "{label} on {id}: exactly one request answers 200, got statuses {statuses:?}"
    );
    winners[0]
}
