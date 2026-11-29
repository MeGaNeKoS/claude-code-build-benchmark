use std::error::Error;

use crate::services::accounts::store::StoreFuture;

use super::ticket::Ticket;

pub trait TicketStore: Send + Sync {
    fn insert_ticket(&self, ticket: &Ticket) -> StoreFuture<'_, Result<(), TicketStoreError>>;
}

#[derive(Debug, thiserror::Error)]
pub enum TicketStoreError {
    #[error("ticket store is unavailable: {0}")]
    Unavailable(#[source] Box<dyn Error + Send + Sync>),
}
