use std::error::Error;
use std::sync::Arc;

use crate::pkg::clock::Clock;
use crate::services::accounts::actor::Actor;

use super::description::Description;
use super::page::{Page, PageSize};
use super::permissions;
use super::store::{TicketStore, TicketStoreError};
use super::ticket::{NewTicket, Ticket, TicketId};
use super::title::Title;

pub struct TicketDependencies {
    pub store: Arc<dyn TicketStore>,
    pub clock: Arc<dyn Clock>,
}

pub struct TicketService {
    store: Arc<dyn TicketStore>,
    clock: Arc<dyn Clock>,
}

#[derive(Debug, thiserror::Error)]
pub enum OpenTicketError {
    #[error("agents do not open tickets")]
    AgentsDoNotOpenTickets,
    #[error("ticket opening is unavailable: {0}")]
    Unavailable(#[source] Box<dyn Error + Send + Sync>),
}

impl TicketService {
    pub fn new(dependencies: TicketDependencies) -> Self {
        Self {
            store: dependencies.store,
            clock: dependencies.clock,
        }
    }

    pub async fn open_ticket(
        &self,
        actor: &Actor,
        title: Title,
        description: Description,
    ) -> Result<Ticket, OpenTicketError> {
        permissions::may_open_ticket(actor.role)?;
        let ticket = Ticket::open(NewTicket {
            id: TicketId::new_v7(),
            opened_by: actor.account_id,
            title,
            description,
            now: self.clock.now(),
        });
        self.store.insert_ticket(&ticket).await?;
        Ok(ticket)
    }

    pub async fn list_tickets(
        &self,
        actor: &Actor,
        after: Option<TicketId>,
        page_size: PageSize,
    ) -> Result<Page<Ticket>, SeeTicketError> {
        if let Some(after) = after {
            self.require_issued_cursor(actor, after).await?;
        }
        let scope = permissions::ticket_scope_for(actor);
        let fetched = self
            .store
            .list_tickets(scope, after, page_size.fetch_count())
            .await?;
        Ok(Page::from_fetched(fetched, page_size))
    }

    async fn require_issued_cursor(
        &self,
        actor: &Actor,
        after: TicketId,
    ) -> Result<(), SeeTicketError> {
        let ticket = self
            .store
            .find_ticket(after)
            .await?
            .ok_or(SeeTicketError::CursorUnknown)?;
        if !permissions::may_see_ticket(actor, &ticket) {
            return Err(SeeTicketError::CursorUnknown);
        }
        Ok(())
    }

    pub async fn ticket_for(&self, actor: &Actor, id: TicketId) -> Result<Ticket, SeeTicketError> {
        let ticket = self
            .store
            .find_ticket(id)
            .await?
            .ok_or(SeeTicketError::NotFound)?;
        if !permissions::may_see_ticket(actor, &ticket) {
            return Err(SeeTicketError::NotFound);
        }
        Ok(ticket)
    }
}

#[derive(Debug, thiserror::Error)]
pub enum SeeTicketError {
    #[error("no ticket is visible to this actor with this id")]
    NotFound,
    #[error("cursor was not issued to this actor")]
    CursorUnknown,
    #[error("ticket reading is unavailable: {0}")]
    Unavailable(#[source] Box<dyn Error + Send + Sync>),
}

impl From<TicketStoreError> for OpenTicketError {
    fn from(error: TicketStoreError) -> Self {
        match error {
            TicketStoreError::Unavailable(cause) => Self::Unavailable(cause),
        }
    }
}

impl From<TicketStoreError> for SeeTicketError {
    fn from(error: TicketStoreError) -> Self {
        match error {
            TicketStoreError::Unavailable(cause) => Self::Unavailable(cause),
        }
    }
}
