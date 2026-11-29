use std::error::Error;
use std::sync::Arc;

use crate::pkg::clock::Clock;
use crate::services::accounts::actor::Actor;

use super::comment::{Comment, CommentBody, CommentId, NewComment};
use super::description::Description;
use time::OffsetDateTime;

use super::lifecycle::{self, TICKET_WINDOW, TicketChange, TransitionRefusal, WriteState};
use super::page::{Page, PageSize};
use super::permissions;
use super::store::{TicketStore, TicketStoreError};
use super::ticket::{NewTicket, Ticket, TicketId, TicketStatus};
use super::title::Title;

const CLOSE_BATCH_SIZE: u32 = 100;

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
    ) -> Result<Page<Ticket, TicketId>, SeeTicketError> {
        if let Some(after) = after {
            self.require_issued_cursor(actor, after).await?;
        }
        let scope = permissions::ticket_scope_for(actor);
        let fetched = self
            .store
            .list_tickets(scope, after, page_size.fetch_count())
            .await?;
        Ok(Page::from_fetched(fetched, page_size, Ticket::id))
    }

    pub async fn add_comment(
        &self,
        actor: &Actor,
        ticket_id: TicketId,
        body: CommentBody,
    ) -> Result<Comment, CommentError> {
        let ticket = self
            .visible_ticket(actor, ticket_id)
            .await?
            .ok_or(CommentError::NotFound)?;
        let now = self.clock.now();
        if let WriteState::Closed { closed_at } = lifecycle::write_state(&ticket, now) {
            return Err(CommentError::TicketClosed { closed_at });
        }
        let comment = Comment::write(NewComment {
            id: CommentId::new_v7(),
            ticket_id,
            author_id: actor.account_id,
            author_role: actor.role,
            body,
            created_at: now,
        });
        self.store.insert_comment(&comment).await?;
        Ok(comment)
    }

    pub async fn list_comments(
        &self,
        actor: &Actor,
        ticket_id: TicketId,
        after: Option<CommentId>,
        page_size: PageSize,
    ) -> Result<Page<Comment, CommentId>, CommentError> {
        self.visible_ticket(actor, ticket_id)
            .await?
            .ok_or(CommentError::NotFound)?;
        if let Some(after) = after
            && !self.store.has_comment(ticket_id, after).await?
        {
            return Err(CommentError::CursorUnknown);
        }
        let fetched = self
            .store
            .list_comments(ticket_id, after, page_size.fetch_count())
            .await?;
        Ok(Page::from_fetched(fetched, page_size, Comment::id))
    }

    pub async fn take_ticket(
        &self,
        actor: &Actor,
        id: TicketId,
    ) -> Result<Ticket, ChangeTicketError> {
        self.apply_change(actor, id, TicketChange::Take { by: *actor })
            .await
    }

    pub async fn resolve_ticket(
        &self,
        actor: &Actor,
        id: TicketId,
    ) -> Result<Ticket, ChangeTicketError> {
        self.apply_change(actor, id, TicketChange::Resolve { by: *actor })
            .await
    }

    pub async fn reopen_ticket(
        &self,
        actor: &Actor,
        id: TicketId,
    ) -> Result<Ticket, ChangeTicketError> {
        self.apply_change(actor, id, TicketChange::Reopen { by: *actor })
            .await
    }

    pub async fn close_expired_tickets(&self) -> Result<u32, TicketStoreError> {
        let mut total = 0;
        loop {
            let now = self.clock.now();
            let batch = self
                .store
                .list_resolved_before(now - TICKET_WINDOW, CLOSE_BATCH_SIZE)
                .await?;
            let closed = self.close_batch(&batch, now).await?;
            total += closed;
            if batch.len() < CLOSE_BATCH_SIZE as usize || closed == 0 {
                return Ok(total);
            }
        }
    }

    async fn close_batch(
        &self,
        batch: &[Ticket],
        now: OffsetDateTime,
    ) -> Result<u32, TicketStoreError> {
        let mut closed = 0;
        for ticket in batch {
            match lifecycle::transition(ticket, TicketChange::Close, now) {
                Ok(next) => {
                    if self
                        .store
                        .update_ticket_status(&next, TicketStatus::Resolved)
                        .await?
                    {
                        closed += 1;
                    } else {
                        tracing::warn!(ticket_id = ?ticket.id(), "ticket changed during the close pass");
                    }
                }
                Err(refusal) => {
                    tracing::warn!(ticket_id = ?ticket.id(), ?refusal, "closing the ticket was refused");
                }
            }
        }
        Ok(closed)
    }

    async fn apply_change(
        &self,
        actor: &Actor,
        id: TicketId,
        change: TicketChange,
    ) -> Result<Ticket, ChangeTicketError> {
        let ticket = self
            .visible_ticket(actor, id)
            .await?
            .ok_or(ChangeTicketError::NotFound)?;
        let now = self.clock.now();
        let next =
            lifecycle::transition(&ticket, change, now).map_err(ChangeTicketError::Refused)?;
        if !self
            .store
            .update_ticket_status(&next, ticket.status())
            .await?
        {
            return Err(ChangeTicketError::Raced);
        }
        Ok(next)
    }

    async fn visible_ticket(
        &self,
        actor: &Actor,
        id: TicketId,
    ) -> Result<Option<Ticket>, TicketStoreError> {
        let ticket = self.store.find_ticket(id).await?;
        Ok(ticket.filter(|ticket| permissions::may_see_ticket(actor, ticket)))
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

#[derive(Debug, thiserror::Error)]
pub enum CommentError {
    #[error("no ticket is visible to this actor with this id")]
    NotFound,
    #[error("cursor does not name a comment on this ticket")]
    CursorUnknown,
    #[error("the ticket does not accept comments")]
    TicketClosed { closed_at: Option<OffsetDateTime> },
    #[error("comment storage is unavailable: {0}")]
    Unavailable(#[source] Box<dyn Error + Send + Sync>),
}

#[derive(Debug, thiserror::Error)]
pub enum ChangeTicketError {
    #[error("no ticket is visible to this actor with this id")]
    NotFound,
    #[error("the ticket change is refused: {0:?}")]
    Refused(TransitionRefusal),
    #[error("the ticket changed while this request ran")]
    Raced,
    #[error("ticket change storage is unavailable: {0}")]
    Unavailable(#[source] Box<dyn Error + Send + Sync>),
}

impl From<TicketStoreError> for ChangeTicketError {
    fn from(error: TicketStoreError) -> Self {
        match error {
            TicketStoreError::Unavailable(cause) => Self::Unavailable(cause),
        }
    }
}

impl From<TicketStoreError> for CommentError {
    fn from(error: TicketStoreError) -> Self {
        match error {
            TicketStoreError::Unavailable(cause) => Self::Unavailable(cause),
        }
    }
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
