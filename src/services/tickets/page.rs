use super::ticket::{Ticket, TicketId};

pub const DEFAULT_PAGE_SIZE: u32 = 50;
pub const MAX_PAGE_SIZE: u32 = 100;

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct PageSize(u32);

#[derive(Debug, thiserror::Error)]
#[error("limit must be a whole number from 1 to {}", MAX_PAGE_SIZE)]
pub struct PageSizeError;

impl PageSize {
    pub fn parse(raw: Option<u32>) -> Result<PageSize, PageSizeError> {
        match raw.unwrap_or(DEFAULT_PAGE_SIZE) {
            count @ 1..=MAX_PAGE_SIZE => Ok(PageSize(count)),
            _ => Err(PageSizeError),
        }
    }

    pub fn count(self) -> usize {
        self.0 as usize
    }

    pub fn fetch_count(self) -> u32 {
        self.0 + 1
    }
}

pub struct Page<T> {
    pub items: Vec<T>,
    pub next_after: Option<TicketId>,
}

impl Page<Ticket> {
    pub fn from_fetched(mut fetched: Vec<Ticket>, size: PageSize) -> Page<Ticket> {
        let has_more = fetched.len() > size.count();
        fetched.truncate(size.count());
        let next_after = if has_more {
            fetched.last().map(Ticket::id)
        } else {
            None
        };
        Page {
            items: fetched,
            next_after,
        }
    }
}
