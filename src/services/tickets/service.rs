use std::error::Error;
use std::sync::Arc;

use crate::pkg::clock::Clock;
use crate::services::accounts::actor::Actor;

use super::description::Description;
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
}

impl From<TicketStoreError> for OpenTicketError {
    fn from(error: TicketStoreError) -> Self {
        match error {
            TicketStoreError::Unavailable(cause) => Self::Unavailable(cause),
        }
    }
}
