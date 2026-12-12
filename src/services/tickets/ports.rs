use std::{future::Future, pin::Pin};

use crate::services::accounts::{AccountActor, AccountId};

use super::model::{
    CommentRecord, CommentRows, IdempotencyKey, NewComment, NewTicket, PageCursor, TicketId,
    TicketRecord, TicketRows,
};

pub type TicketFuture<'a, T> = Pin<Box<dyn Future<Output = T> + Send + 'a>>;

pub trait TicketRepository: Send + Sync {
    fn find_visible_ticket(
        &self,
        actor: AccountActor,
        ticket_id: TicketId,
    ) -> TicketFuture<'_, Result<Option<TicketRecord>, TicketRepositoryError>>;

    fn list_visible_tickets(
        &self,
        actor: AccountActor,
        after: Option<PageCursor>,
        limit: u16,
    ) -> TicketFuture<'_, Result<TicketRows, TicketRepositoryError>>;

    fn list_visible_comments(
        &self,
        actor: AccountActor,
        ticket_id: TicketId,
        after: Option<PageCursor>,
        limit: u16,
    ) -> TicketFuture<'_, Result<Option<(TicketRecord, CommentRows)>, TicketRepositoryError>>;

    fn begin_write(
        &self,
    ) -> TicketFuture<'_, Result<Box<dyn TicketWriteTransaction>, TicketRepositoryError>>;
}

pub trait TicketWriteTransaction: Send {
    fn find_visible_ticket(
        &mut self,
        actor: AccountActor,
        ticket_id: TicketId,
    ) -> TicketFuture<'_, Result<Option<TicketRecord>, TicketRepositoryError>>;

    fn find_creation_replay(
        &mut self,
        owner_id: AccountId,
        key: IdempotencyKey,
    ) -> TicketFuture<'_, Result<Option<TicketRecord>, TicketRepositoryError>>;

    fn find_comment_replay(
        &mut self,
        ticket_id: TicketId,
        author_id: AccountId,
        key: IdempotencyKey,
    ) -> TicketFuture<'_, Result<Option<CommentRecord>, TicketRepositoryError>>;

    fn insert_ticket(
        &mut self,
        ticket: NewTicket,
    ) -> TicketFuture<'_, Result<TicketRecord, TicketRepositoryError>>;

    fn insert_comment(
        &mut self,
        comment: NewComment,
    ) -> TicketFuture<'_, Result<CommentRecord, TicketRepositoryError>>;

    fn update_ticket(
        &mut self,
        ticket: &TicketRecord,
    ) -> TicketFuture<'_, Result<(), TicketRepositoryError>>;

    fn commit(
        self: Box<Self>,
    ) -> Pin<Box<dyn Future<Output = Result<(), TicketRepositoryError>> + Send>>;
}

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub enum TicketRepositoryError {
    Unavailable,
    InvalidData,
    Conflict,
}

impl std::fmt::Display for TicketRepositoryError {
    fn fmt(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        formatter.write_str(match self {
            Self::Unavailable => "ticket storage is unavailable",
            Self::InvalidData => "ticket storage contains invalid data",
            Self::Conflict => "ticket storage rejected the write",
        })
    }
}

impl std::error::Error for TicketRepositoryError {}
