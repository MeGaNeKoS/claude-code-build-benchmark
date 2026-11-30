use serde_json::{Value, json};

use crate::harness::caller::{
    add_comment, agent_token, customer_token, get_ticket, item_ids, listed_comments,
    open_ticket_as, sign_up_customer, ticket_action, ticket_id,
};
use crate::harness::directory::TestDirectory;
use crate::harness::paging::walk_pages;
use crate::harness::process::Process;
use crate::harness::records::{account_ids_with_role, account_rows_by_email};
use crate::harness::values::sorted_keys;

const COMMENT_KEYS: [&str; 6] = [
    "author_id",
    "author_role",
    "body",
    "created_at",
    "id",
    "ticket_id",
];
const ACCOUNT_ID_COLUMN: usize = 0;
const AGENT_ROLE: &str = "agent";
const CUSTOMER_ROLE: &str = "customer";
const TAKE_ACTION: &str = "take";
const RESOLVE_ACTION: &str = "resolve";
const THREAD_PAGE_LIMIT: &str = "2";
const LONG_BODY_CHARS: usize = 5_000;

struct Stage {
    label: &'static str,
    taken: bool,
    resolved: bool,
}

const STAGES: [Stage; 3] = [
    Stage {
        label: "open",
        taken: false,
        resolved: false,
    },
    Stage {
        label: "in_progress",
        taken: true,
        resolved: false,
    },
    Stage {
        label: "resolved",
        taken: true,
        resolved: true,
    },
];

fn ticket_snapshot(address: std::net::SocketAddr, token: &str, id: &str) -> Value {
    let response = get_ticket(address, token, id);
    assert_eq!(response.status(), 200, "the ticket read");
    response.json()
}

fn comment_id(comment: &Value) -> String {
    comment["id"]
        .as_str()
        .expect("the comment has an id")
        .to_owned()
}

fn assert_state_unchanged(before: &Value, after: &Value, label: &str) {
    for field in ["status", "assigned_to", "resolved_at"] {
        assert_eq!(after[field], before[field], "{label}: {field}");
    }
}

#[tokio::test]
async fn opener_and_agent_comment_and_the_ticket_status_holds() {
    let directory = TestDirectory::create("tickets-comments-status");
    let mut process = Process::spawn(&directory, &[]);
    process.wait_until_serving();
    let address = process.address();
    let (email, _) = sign_up_customer(address);
    let opener = customer_token(address, &email);
    let agent = agent_token(&process);
    let database = directory.database_path();
    let opener_id = account_rows_by_email(&database, &email).await[0][ACCOUNT_ID_COLUMN].clone();
    let agent_id = account_ids_with_role(&database, AGENT_ROLE).await[0].clone();

    for stage in STAGES {
        let id = ticket_id(&open_ticket_as(address, &opener, stage.label));
        if stage.taken {
            assert_eq!(
                ticket_action(address, &agent, &id, TAKE_ACTION).status(),
                200,
                "{}: take",
                stage.label
            );
        }
        if stage.resolved {
            assert_eq!(
                ticket_action(address, &agent, &id, RESOLVE_ACTION).status(),
                200,
                "{}: resolve",
                stage.label
            );
        }

        let before = ticket_snapshot(address, &opener, &id);
        let opener_posted = add_comment(address, &opener, &id, &json!({"body": "Any update?"}));
        assert_eq!(
            opener_posted.status(),
            201,
            "{}: opener comment",
            stage.label
        );
        let opener_comment = opener_posted.json();
        assert_eq!(
            sorted_keys(&opener_comment),
            COMMENT_KEYS,
            "{}: opener comment keys",
            stage.label
        );
        assert_eq!(
            opener_comment["author_role"],
            json!(CUSTOMER_ROLE),
            "{}: opener role",
            stage.label
        );
        assert_eq!(
            opener_comment["author_id"],
            json!(opener_id),
            "{}: opener id",
            stage.label
        );
        let after_opener = ticket_snapshot(address, &opener, &id);
        assert_state_unchanged(&before, &after_opener, stage.label);
        assert_eq!(
            after_opener["updated_at"], opener_comment["created_at"],
            "{}: updated_at after the opener comment",
            stage.label
        );

        let agent_posted = add_comment(address, &agent, &id, &json!({"body": "On it."}));
        assert_eq!(agent_posted.status(), 201, "{}: agent comment", stage.label);
        let agent_comment = agent_posted.json();
        assert_eq!(
            sorted_keys(&agent_comment),
            COMMENT_KEYS,
            "{}: agent comment keys",
            stage.label
        );
        assert_eq!(
            agent_comment["author_role"],
            json!(AGENT_ROLE),
            "{}: agent role",
            stage.label
        );
        assert_eq!(
            agent_comment["author_id"],
            json!(agent_id),
            "{}: agent id",
            stage.label
        );
        let after_agent = ticket_snapshot(address, &opener, &id);
        assert_state_unchanged(&before, &after_agent, stage.label);
        assert_eq!(
            after_agent["updated_at"], agent_comment["created_at"],
            "{}: updated_at after the agent comment",
            stage.label
        );
    }
}

#[tokio::test]
async fn comments_list_oldest_first_and_page_once_each() {
    let directory = TestDirectory::create("tickets-comments-paging");
    let mut process = Process::spawn(&directory, &[]);
    process.wait_until_serving();
    let address = process.address();
    let (email, _) = sign_up_customer(address);
    let opener = customer_token(address, &email);
    let agent = agent_token(&process);
    let id = ticket_id(&open_ticket_as(address, &opener, "Thread"));

    let mut posted_ids = Vec::new();
    for number in 1..=5 {
        let author = if number % 2 == 1 { &opener } else { &agent };
        let posted = add_comment(
            address,
            author,
            &id,
            &json!({"body": format!("comment {number}")}),
        );
        assert_eq!(posted.status(), 201, "comment {number}");
        posted_ids.push(comment_id(&posted.json()));
    }

    let listing = listed_comments(address, &opener, &id, &[]);
    assert_eq!(
        item_ids(&listing),
        posted_ids,
        "the comments in posting order"
    );
    assert_eq!(listing["next_cursor"], json!(null), "the last cursor");

    let pages = walk_pages(
        |query| listed_comments(address, &opener, &id, query),
        THREAD_PAGE_LIMIT,
    );
    let sizes: Vec<usize> = pages.iter().map(|page| page.ids.len()).collect();
    assert_eq!(sizes, [2, 2, 1], "the page sizes");
    let joined: Vec<String> = pages.into_iter().flat_map(|page| page.ids).collect();
    assert_eq!(joined, posted_ids, "the pages joined");

    let agent_listing = listed_comments(address, &agent, &id, &[]);
    assert_eq!(item_ids(&agent_listing), posted_ids, "the agent's comments");
}

#[tokio::test]
async fn a_comment_body_is_trimmed_and_counted_in_characters() {
    let directory = TestDirectory::create("tickets-comments-body");
    let mut process = Process::spawn(&directory, &[]);
    process.wait_until_serving();
    let address = process.address();
    let (email, _) = sign_up_customer(address);
    let opener = customer_token(address, &email);
    let id = ticket_id(&open_ticket_as(address, &opener, "Long thread"));

    let trimmed = add_comment(address, &opener, &id, &json!({"body": "  hello  "}));
    assert_eq!(trimmed.status(), 201, "the padded comment");
    assert_eq!(trimmed.json()["body"], json!("hello"), "the trimmed body");

    let long_body = "é".repeat(LONG_BODY_CHARS);
    let long = add_comment(address, &opener, &id, &json!({"body": long_body}));
    assert_eq!(long.status(), 201, "the 5,000 character comment");
    assert_eq!(long.json()["body"], json!(long_body), "the long body");
}
