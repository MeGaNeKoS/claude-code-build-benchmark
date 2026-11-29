use std::error::Error;

use time::OffsetDateTime;

use crate::services::accounts::store::StoreFuture;

use super::comment::{Comment, CommentId};
use super::ticket::{Ticket, TicketId, TicketScope, TicketStatus};

pub trait TicketStore: Send + Sync {
    fn insert_ticket(&self, ticket: &Ticket) -> StoreFuture<'_, Result<(), TicketStoreError>>;

    fn insert_comment(&self, comment: &Comment) -> StoreFuture<'_, Result<(), TicketStoreError>>;

    fn has_comment(
        &self,
        ticket_id: TicketId,
        id: CommentId,
    ) -> StoreFuture<'_, Result<bool, TicketStoreError>>;

    fn list_comments(
        &self,
        ticket_id: TicketId,
        after: Option<CommentId>,
        fetch_count: u32,
    ) -> StoreFuture<'_, Result<Vec<Comment>, TicketStoreError>>;

    fn list_tickets(
        &self,
        scope: TicketScope,
        after: Option<TicketId>,
        fetch_count: u32,
    ) -> StoreFuture<'_, Result<Vec<Ticket>, TicketStoreError>>;

    fn find_ticket(
        &self,
        id: TicketId,
    ) -> StoreFuture<'_, Result<Option<Ticket>, TicketStoreError>>;

    fn update_ticket_status(
        &self,
        ticket: &Ticket,
        expected: TicketStatus,
    ) -> StoreFuture<'_, Result<bool, TicketStoreError>>;

    fn list_resolved_before(
        &self,
        cutoff: OffsetDateTime,
        limit: u32,
    ) -> StoreFuture<'_, Result<Vec<Ticket>, TicketStoreError>>;
}

#[derive(Debug, thiserror::Error)]
pub enum TicketStoreError {
    #[error("ticket store is unavailable: {0}")]
    Unavailable(#[source] Box<dyn Error + Send + Sync>),
}
