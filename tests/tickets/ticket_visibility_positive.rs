use std::net::SocketAddr;

use serde_json::json;

use crate::harness::caller::{
    agent_token, customer_token, get_ticket, item_ids, listed_tickets, open_ticket_as,
    sign_up_customer, ticket_id,
};
use crate::harness::directory::TestDirectory;
use crate::harness::process::Process;

const FIRST_PAGE_LIMIT: &str = "3";
const MAXIMUM_PAGE_LIMIT: &str = "100";
const DEFAULT_PAGE_SIZE: usize = 50;
const MAXIMUM_PAGE_SIZE: usize = 100;
const MAX_PAGES: usize = 20;

struct Page {
    ids: Vec<String>,
    next_cursor: Option<String>,
}

fn walk_pages(address: SocketAddr, token: &str, limit: &str) -> Vec<Page> {
    let mut pages = Vec::new();
    let mut cursor: Option<String> = None;
    loop {
        assert!(
            pages.len() < MAX_PAGES,
            "the listing did not end within {MAX_PAGES} pages"
        );
        let mut query = vec![("limit", limit)];
        if let Some(value) = cursor.as_deref() {
            query.push(("cursor", value));
        }
        let listing = listed_tickets(address, token, &query);
        let next_cursor = listing["next_cursor"].as_str().map(str::to_owned);
        pages.push(Page {
            ids: item_ids(&listing),
            next_cursor: next_cursor.clone(),
        });
        match next_cursor {
            Some(next) => cursor = Some(next),
            None => return pages,
        }
    }
}

fn newest_first(opened_in_order: &[String]) -> Vec<String> {
    opened_in_order.iter().rev().cloned().collect()
}

#[tokio::test]
async fn each_caller_lists_what_it_may_see_newest_first() {
    let directory = TestDirectory::create("tickets-visibility-lists");
    let mut process = Process::spawn(&directory, &[]);
    process.wait_until_serving();
    let address = process.address();
    let (a_email, _) = sign_up_customer(address);
    let (b_email, _) = sign_up_customer(address);
    let a_token = customer_token(address, &a_email);
    let b_token = customer_token(address, &b_email);
    let agent = agent_token(&process);

    let mut a_opened = Vec::new();
    let mut b_opened = Vec::new();
    let mut all_opened = Vec::new();
    for (owner, title) in [
        (&a_token, "A first"),
        (&b_token, "B first"),
        (&a_token, "A second"),
        (&b_token, "B second"),
        (&a_token, "A third"),
    ] {
        let id = ticket_id(&open_ticket_as(address, owner, title));
        if owner == &a_token {
            a_opened.push(id.clone());
        } else {
            b_opened.push(id.clone());
        }
        all_opened.push(id);
    }

    let a_listing = listed_tickets(address, &a_token, &[]);
    assert_eq!(item_ids(&a_listing), newest_first(&a_opened), "A's list");
    assert_eq!(a_listing["next_cursor"], json!(null), "A's cursor");

    let b_listing = listed_tickets(address, &b_token, &[]);
    assert_eq!(item_ids(&b_listing), newest_first(&b_opened), "B's list");
    assert_eq!(b_listing["next_cursor"], json!(null), "B's cursor");

    let agent_listing = listed_tickets(address, &agent, &[]);
    assert_eq!(
        item_ids(&agent_listing),
        newest_first(&all_opened),
        "the agent's list"
    );
    assert_eq!(
        agent_listing["next_cursor"],
        json!(null),
        "the agent's cursor"
    );
}

#[tokio::test]
async fn paging_returns_every_ticket_once() {
    let directory = TestDirectory::create("tickets-visibility-paging");
    let mut process = Process::spawn(&directory, &[]);
    process.wait_until_serving();
    let address = process.address();
    let (email, _) = sign_up_customer(address);
    let token = customer_token(address, &email);
    let opened: Vec<String> = (1..=7)
        .map(|number| {
            ticket_id(&open_ticket_as(
                address,
                &token,
                &format!("Ticket {number}"),
            ))
        })
        .collect();
    let expected = newest_first(&opened);

    let pages = walk_pages(address, &token, FIRST_PAGE_LIMIT);
    let sizes: Vec<usize> = pages.iter().map(|page| page.ids.len()).collect();
    assert_eq!(sizes, [3, 3, 1], "the customer's page sizes");
    let cursors_set: Vec<bool> = pages
        .iter()
        .map(|page| page.next_cursor.is_some())
        .collect();
    assert_eq!(cursors_set, [true, true, false], "the customer's cursors");
    let joined: Vec<String> = pages.into_iter().flat_map(|page| page.ids).collect();
    assert_eq!(joined, expected, "the customer's pages joined");

    let (other_email, _) = sign_up_customer(address);
    let other_token = customer_token(address, &other_email);
    let other_ticket = ticket_id(&open_ticket_as(address, &other_token, "Another customer"));
    let agent = agent_token(&process);
    let mut agent_expected = vec![other_ticket];
    agent_expected.extend(expected);

    let agent_pages = walk_pages(address, &agent, FIRST_PAGE_LIMIT);
    let agent_sizes: Vec<usize> = agent_pages.iter().map(|page| page.ids.len()).collect();
    assert_eq!(agent_sizes, [3, 3, 2], "the agent's page sizes");
    let agent_cursors_set: Vec<bool> = agent_pages
        .iter()
        .map(|page| page.next_cursor.is_some())
        .collect();
    assert_eq!(
        agent_cursors_set,
        [true, true, false],
        "the agent's cursors"
    );
    let agent_joined: Vec<String> = agent_pages.into_iter().flat_map(|page| page.ids).collect();
    assert_eq!(agent_joined, agent_expected, "the agent's pages joined");
}

#[tokio::test]
async fn the_default_and_maximum_page_sizes() {
    let directory = TestDirectory::create("tickets-visibility-sizes");
    let mut process = Process::spawn(&directory, &[]);
    process.wait_until_serving();
    let address = process.address();
    let (email, _) = sign_up_customer(address);
    let token = customer_token(address, &email);
    let opened: Vec<String> = (1..=101)
        .map(|number| {
            ticket_id(&open_ticket_as(
                address,
                &token,
                &format!("Ticket {number}"),
            ))
        })
        .collect();

    let default_listing = listed_tickets(address, &token, &[]);
    assert_eq!(
        item_ids(&default_listing).len(),
        DEFAULT_PAGE_SIZE,
        "the default page size"
    );
    assert!(
        default_listing["next_cursor"].is_string(),
        "the default page has no cursor"
    );

    let maximum_listing = listed_tickets(address, &token, &[("limit", MAXIMUM_PAGE_LIMIT)]);
    let maximum_ids = item_ids(&maximum_listing);
    assert_eq!(
        maximum_ids.len(),
        MAXIMUM_PAGE_SIZE,
        "the maximum page size"
    );
    let maximum_cursor = maximum_listing["next_cursor"]
        .as_str()
        .expect("the maximum page has a cursor")
        .to_owned();

    let last_listing = listed_tickets(
        address,
        &token,
        &[("limit", MAXIMUM_PAGE_LIMIT), ("cursor", &maximum_cursor)],
    );
    assert_eq!(item_ids(&last_listing).len(), 1, "the last page size");
    assert_eq!(last_listing["next_cursor"], json!(null), "the last cursor");

    let mut every_ticket = maximum_ids;
    every_ticket.extend(item_ids(&last_listing));
    assert_eq!(every_ticket, newest_first(&opened), "the pages joined");
}

#[tokio::test]
async fn opener_and_agent_read_a_ticket() {
    let directory = TestDirectory::create("tickets-visibility-read");
    let mut process = Process::spawn(&directory, &[]);
    process.wait_until_serving();
    let address = process.address();
    let (email, _) = sign_up_customer(address);
    let token = customer_token(address, &email);
    let agent = agent_token(&process);
    let opened = open_ticket_as(address, &token, "Printer down");
    let id = ticket_id(&opened);

    let by_opener = get_ticket(address, &token, &id);
    assert_eq!(by_opener.status(), 200, "the opener's read");
    assert_eq!(
        by_opener.json(),
        opened,
        "the opener's read differs from the open"
    );

    let by_agent = get_ticket(address, &agent, &id);
    assert_eq!(by_agent.status(), 200, "the agent's read");
    assert_eq!(
        by_agent.json(),
        opened,
        "the agent's read differs from the open"
    );
}
