use std::net::SocketAddr;

use serde_json::json;
use time::OffsetDateTime;

use crate::harness::caller::{
    add_comment, applied_change, listed_comments, open_ticket_as, ticket_action, ticket_id,
    ticket_read,
};
use crate::harness::database::Database;
use crate::harness::directory::TestDirectory;
use crate::harness::http::Response;
use crate::harness::process::{AGENT_EMAIL_VARIABLE, Process};
use crate::harness::values::rfc3339;

pub const CLOSE_PASS_MARKER: &str = "close pass";
pub const TAKE_ACTION: &str = "take";
pub const RESOLVE_ACTION: &str = "resolve";
pub const REOPEN_ACTION: &str = "reopen";
const SETUP_COMMENT: &str = "Set up the thread";
const LATE_COMMENT: &str = "Still there?";
const TICKET_CLOSED_CODE: &str = "ticket_closed";
const REOPEN_WINDOW_ENDED_CODE: &str = "reopen_window_ended";

pub struct Parties<'a> {
    pub address: SocketAddr,
    pub opener: &'a str,
    pub agent: &'a str,
}

#[derive(Clone, Copy, Debug)]
pub enum Attempt {
    OpenerComments,
    AgentComments,
    AgentTakes,
    AgentResolves,
    OpenerReopens,
}

pub const ATTEMPTS: [Attempt; 5] = [
    Attempt::OpenerComments,
    Attempt::AgentComments,
    Attempt::AgentTakes,
    Attempt::AgentResolves,
    Attempt::OpenerReopens,
];

impl Attempt {
    fn send(self, parties: &Parties, id: &str) -> Response {
        match self {
            Self::OpenerComments => add_comment(
                parties.address,
                parties.opener,
                id,
                &json!({"body": LATE_COMMENT}),
            ),
            Self::AgentComments => add_comment(
                parties.address,
                parties.agent,
                id,
                &json!({"body": LATE_COMMENT}),
            ),
            Self::AgentTakes => ticket_action(parties.address, parties.agent, id, TAKE_ACTION),
            Self::AgentResolves => {
                ticket_action(parties.address, parties.agent, id, RESOLVE_ACTION)
            }
            Self::OpenerReopens => {
                ticket_action(parties.address, parties.opener, id, REOPEN_ACTION)
            }
        }
    }

    fn refusal(self, closed_text: &str) -> (&'static str, String) {
        match self {
            Self::OpenerReopens => (
                REOPEN_WINDOW_ENDED_CODE,
                format!("the reopen window ended at {closed_text}"),
            ),
            _ => (
                TICKET_CLOSED_CODE,
                format!("this ticket closed at {closed_text}; nothing on it changes"),
            ),
        }
    }
}

pub fn resolved_ticket(parties: &Parties, title: &str) -> String {
    let id = ticket_id(&open_ticket_as(parties.address, parties.opener, title));
    let comment = add_comment(
        parties.address,
        parties.opener,
        &id,
        &json!({"body": SETUP_COMMENT}),
    );
    assert_eq!(comment.status(), 201, "the setup comment on {title}");
    applied_change(parties.address, parties.agent, &id, TAKE_ACTION);
    applied_change(parties.address, parties.agent, &id, RESOLVE_ACTION);
    id
}

pub async fn date_resolution(directory: &TestDirectory, id: &str, resolved_at: OffsetDateTime) {
    let database = Database::open(&directory.database_path()).await;
    database.date_resolved_ticket(id, resolved_at).await;
    database.close().await;
}

pub fn start_after_stopping(previous: &mut Process, directory: &TestDirectory) -> Process {
    previous.stop();
    let agent_email = previous.agent_email().to_owned();
    let mut next = Process::spawn(
        directory,
        &[(AGENT_EMAIL_VARIABLE, Some(agent_email.as_str()))],
    );
    next.wait_for_stdout_line(|line| line.contains(CLOSE_PASS_MARKER));
    next.wait_until_serving();
    next
}

pub fn assert_every_change_refused(parties: &Parties, id: &str, closed_text: &str) {
    let before = ticket_read(parties.address, parties.opener, id);
    let comments_before = listed_comments(parties.address, parties.opener, id, &[]);
    for attempt in ATTEMPTS {
        let refused = attempt.send(parties, id);
        let (code, detail) = attempt.refusal(closed_text);
        assert_eq!(refused.status(), 409, "{attempt:?}: status");
        let body = refused.json();
        assert_eq!(body["code"], json!(code), "{attempt:?}: code");
        assert_eq!(body["detail"], json!(detail), "{attempt:?}: detail");
    }
    assert_eq!(
        ticket_read(parties.address, parties.opener, id),
        before,
        "the ticket after every refusal"
    );
    assert_eq!(
        listed_comments(parties.address, parties.opener, id, &[]),
        comments_before,
        "the comments after every refusal"
    );
}

pub fn ended_text(resolved_at: OffsetDateTime) -> String {
    rfc3339(resolved_at + crate::harness::values::TICKET_WINDOW)
}
