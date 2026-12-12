use std::{
    error::Error,
    fmt::{Display, Formatter},
    sync::Arc,
};

use crate::{
    pkg::clock::{Clock, UtcMillis},
    services::accounts::{AccountActor, AccountRole},
};

use super::{
    CommentBody, CommentPage, IdempotencyKey, NewComment, NewTicket, PageCursor,
    StoredTicketStatus, TicketDescription, TicketId, TicketPage, TicketRecord, TicketRepository,
    TicketRepositoryError, TicketStatus, TicketTitle, TicketValueError, TicketView,
};

#[derive(Clone)]
pub struct TicketsService {
    repository: Arc<dyn TicketRepository>,
    clock: Arc<dyn Clock>,
}

impl TicketsService {
    pub fn new(repository: Arc<dyn TicketRepository>, clock: Arc<dyn Clock>) -> Self {
        Self { repository, clock }
    }

    pub async fn create_ticket(
        &self,
        actor: AccountActor,
        title: TicketTitle,
        description: TicketDescription,
        key: IdempotencyKey,
    ) -> Result<(TicketView, bool), TicketServiceError> {
        if actor.role != AccountRole::Customer {
            return Err(TicketServiceError::PermissionRequired);
        }
        let mut transaction = self
            .repository
            .begin_write()
            .await
            .map_err(map_repository_error)?;
        if let Some(existing) = transaction
            .find_creation_replay(actor.id, key)
            .await
            .map_err(map_repository_error)?
        {
            if existing.title != title || existing.description != description {
                return Err(TicketServiceError::IdempotencyConflict);
            }
            let now = self.now()?;
            transaction.commit().await.map_err(map_repository_error)?;
            return Ok((ticket_view(existing, now)?, true));
        }
        let now = self.now()?;
        let ticket = transaction
            .insert_ticket(NewTicket {
                id: TicketId::new(),
                owner_id: actor.id,
                title,
                description,
                created_at: now,
                creation_key: key,
            })
            .await
            .map_err(map_repository_error)?;
        transaction.commit().await.map_err(map_repository_error)?;
        Ok((ticket_view(ticket, now)?, false))
    }

    pub async fn get_ticket(
        &self,
        actor: AccountActor,
        ticket_id: TicketId,
    ) -> Result<TicketView, TicketServiceError> {
        let ticket = self
            .repository
            .find_visible_ticket(actor, ticket_id)
            .await
            .map_err(map_repository_error)?
            .ok_or(TicketServiceError::NotFound)?;
        ticket_view(ticket, self.now()?)
    }

    pub async fn list_tickets(
        &self,
        actor: AccountActor,
        after: Option<PageCursor>,
        limit: u16,
    ) -> Result<TicketPage, TicketServiceError> {
        let rows = self
            .repository
            .list_visible_tickets(actor, after, limit)
            .await
            .map_err(map_repository_error)?;
        let now = self.now()?;
        let mut items = Vec::with_capacity(rows.items.len());
        for record in rows.items {
            items.push(ticket_view(record, now)?);
        }
        let next_cursor = if rows.has_more {
            items
                .last()
                .map(|item| PageCursor::from_sequence(item.record.sequence))
                .transpose()
                .map_err(map_value_error)?
        } else {
            None
        };
        Ok(TicketPage { items, next_cursor })
    }

    pub async fn list_comments(
        &self,
        actor: AccountActor,
        ticket_id: TicketId,
        after: Option<PageCursor>,
        limit: u16,
    ) -> Result<CommentPage, TicketServiceError> {
        let (_, rows) = self
            .repository
            .list_visible_comments(actor, ticket_id, after, limit)
            .await
            .map_err(map_repository_error)?
            .ok_or(TicketServiceError::NotFound)?;
        let next_cursor = if rows.has_more {
            rows.items
                .last()
                .map(|item| PageCursor::from_sequence(item.sequence))
                .transpose()
                .map_err(map_value_error)?
        } else {
            None
        };
        Ok(CommentPage {
            items: rows.items,
            next_cursor,
        })
    }

    pub async fn create_comment(
        &self,
        actor: AccountActor,
        ticket_id: TicketId,
        body: CommentBody,
        key: IdempotencyKey,
    ) -> Result<(super::CommentRecord, bool), TicketServiceError> {
        let mut transaction = self
            .repository
            .begin_write()
            .await
            .map_err(map_repository_error)?;
        let ticket = transaction
            .find_visible_ticket(actor, ticket_id)
            .await
            .map_err(map_repository_error)?
            .ok_or(TicketServiceError::NotFound)?;
        let now = self.now()?;
        if ticket_view(ticket, now)?.status == TicketStatus::Closed {
            return Err(TicketServiceError::TicketClosed);
        }
        if let Some(existing) = transaction
            .find_comment_replay(ticket_id, actor.id, key)
            .await
            .map_err(map_repository_error)?
        {
            if existing.body != body {
                return Err(TicketServiceError::IdempotencyConflict);
            }
            transaction.commit().await.map_err(map_repository_error)?;
            return Ok((existing, true));
        }
        let comment = transaction
            .insert_comment(NewComment {
                id: uuid::Uuid::new_v4(),
                ticket_id,
                author_id: actor.id,
                body,
                created_at: now,
                idempotency_key: key,
            })
            .await
            .map_err(map_repository_error)?;
        transaction.commit().await.map_err(map_repository_error)?;
        Ok((comment, false))
    }

    pub async fn take_ticket(
        &self,
        actor: AccountActor,
        ticket_id: TicketId,
    ) -> Result<TicketView, TicketServiceError> {
        self.transition(actor, ticket_id, TicketAction::Take).await
    }

    pub async fn resolve_ticket(
        &self,
        actor: AccountActor,
        ticket_id: TicketId,
    ) -> Result<TicketView, TicketServiceError> {
        self.transition(actor, ticket_id, TicketAction::Resolve)
            .await
    }

    pub async fn reopen_ticket(
        &self,
        actor: AccountActor,
        ticket_id: TicketId,
    ) -> Result<TicketView, TicketServiceError> {
        self.transition(actor, ticket_id, TicketAction::Reopen)
            .await
    }

    async fn transition(
        &self,
        actor: AccountActor,
        ticket_id: TicketId,
        action: TicketAction,
    ) -> Result<TicketView, TicketServiceError> {
        match action {
            TicketAction::Take | TicketAction::Resolve if actor.role != AccountRole::Agent => {
                return Err(TicketServiceError::PermissionRequired);
            }
            TicketAction::Reopen if actor.role != AccountRole::Customer => {
                return Err(TicketServiceError::PermissionRequired);
            }
            _ => {}
        }
        let mut transaction = self
            .repository
            .begin_write()
            .await
            .map_err(map_repository_error)?;
        let mut ticket = transaction
            .find_visible_ticket(actor, ticket_id)
            .await
            .map_err(map_repository_error)?
            .ok_or(TicketServiceError::NotFound)?;
        let now = self.now()?;
        let current_view = ticket_view(ticket.clone(), now)?;
        if current_view.status == TicketStatus::Closed {
            return Err(TicketServiceError::TicketClosed);
        }
        match action {
            TicketAction::Take => {
                if ticket.status != StoredTicketStatus::Open {
                    return Err(TicketServiceError::TicketNotOpen);
                }
                ticket.status = StoredTicketStatus::InProgress;
                ticket.assignee_id = Some(actor.id);
                ticket.updated_at = now;
                ticket.resolved_at = None;
            }
            TicketAction::Resolve => {
                if ticket.status != StoredTicketStatus::InProgress {
                    return Err(TicketServiceError::TicketNotInProgress);
                }
                if ticket.assignee_id != Some(actor.id) {
                    return Err(TicketServiceError::PermissionRequired);
                }
                ticket.status = StoredTicketStatus::Resolved;
                ticket.resolved_at = Some(now);
                ticket.updated_at = now;
            }
            TicketAction::Reopen => {
                if ticket.status != StoredTicketStatus::Resolved {
                    return Err(TicketServiceError::TicketNotResolved);
                }
                let resolved_at = ticket
                    .resolved_at
                    .ok_or(TicketServiceError::StoredDataInvalid)?;
                if now.as_i64()
                    >= resolved_at
                        .checked_add(super::CLOSURE_WINDOW_MILLISECONDS_PUBLIC)
                        .map_err(|_| TicketServiceError::StoredDataInvalid)?
                        .as_i64()
                {
                    return Err(TicketServiceError::TicketClosed);
                }
                ticket.status = StoredTicketStatus::Open;
                ticket.assignee_id = None;
                ticket.resolved_at = None;
                ticket.updated_at = now;
            }
        }
        transaction
            .update_ticket(&ticket)
            .await
            .map_err(map_repository_error)?;
        transaction.commit().await.map_err(map_repository_error)?;
        ticket_view(ticket, now)
    }

    fn now(&self) -> Result<UtcMillis, TicketServiceError> {
        self.clock
            .now()
            .map_err(|_| TicketServiceError::ClockUnavailable)
    }
}

fn ticket_view(record: TicketRecord, now: UtcMillis) -> Result<TicketView, TicketServiceError> {
    let (status, effective_updated_at, closed_at) = match record.status {
        StoredTicketStatus::Open => (TicketStatus::Open, record.updated_at, None),
        StoredTicketStatus::InProgress => (TicketStatus::InProgress, record.updated_at, None),
        StoredTicketStatus::Resolved => {
            let resolved_at = record
                .resolved_at
                .ok_or(TicketServiceError::StoredDataInvalid)?;
            let deadline = resolved_at
                .checked_add(super::CLOSURE_WINDOW_MILLISECONDS_PUBLIC)
                .map_err(|_| TicketServiceError::StoredDataInvalid)?;
            if now >= deadline {
                (TicketStatus::Closed, deadline, Some(deadline))
            } else {
                (TicketStatus::Resolved, record.updated_at, None)
            }
        }
    };
    Ok(TicketView {
        record,
        status,
        effective_updated_at,
        closed_at,
    })
}

fn map_repository_error(error: TicketRepositoryError) -> TicketServiceError {
    match error {
        TicketRepositoryError::Unavailable => TicketServiceError::StorageUnavailable,
        TicketRepositoryError::InvalidData => TicketServiceError::StoredDataInvalid,
        TicketRepositoryError::Conflict => TicketServiceError::IdempotencyConflict,
    }
}

fn map_value_error(_: TicketValueError) -> TicketServiceError {
    TicketServiceError::StoredDataInvalid
}

enum TicketAction {
    Take,
    Resolve,
    Reopen,
}

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub enum TicketServiceError {
    PermissionRequired,
    NotFound,
    TicketClosed,
    TicketNotOpen,
    TicketNotInProgress,
    TicketNotResolved,
    IdempotencyConflict,
    StorageUnavailable,
    StoredDataInvalid,
    ClockUnavailable,
}

impl Display for TicketServiceError {
    fn fmt(&self, formatter: &mut Formatter<'_>) -> std::fmt::Result {
        formatter.write_str(match self {
            Self::PermissionRequired => "ticket permission is required",
            Self::NotFound => "ticket was not found",
            Self::TicketClosed => "ticket is closed",
            Self::TicketNotOpen => "ticket is not open",
            Self::TicketNotInProgress => "ticket is not in progress",
            Self::TicketNotResolved => "ticket is not resolved",
            Self::IdempotencyConflict => "idempotency key conflicts with a previous request",
            Self::StorageUnavailable => "ticket storage is unavailable",
            Self::StoredDataInvalid => "stored ticket data is invalid",
            Self::ClockUnavailable => "system clock is unavailable",
        })
    }
}

impl Error for TicketServiceError {}
