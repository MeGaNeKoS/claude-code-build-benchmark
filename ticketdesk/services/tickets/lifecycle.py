from dataclasses import dataclass, replace
from datetime import datetime, timedelta

from ticketdesk.services.accounts.accounts import Actor, Role
from ticketdesk.services.tickets.access import participant_of
from ticketdesk.services.tickets.errors import (
    TicketClosed,
    TicketNotInProgress,
    TicketNotOpen,
    TicketNotResolved,
    TicketPermissionDenied,
    TicketTransitionRefused,
)
from ticketdesk.services.tickets.tickets import Ticket, TicketStatus

REOPEN_WINDOW = timedelta(days=7)


@dataclass(frozen=True)
class Take:
    actor: Actor


@dataclass(frozen=True)
class Resolve:
    actor: Actor


@dataclass(frozen=True)
class Reopen:
    actor: Actor


@dataclass(frozen=True)
class WindowEnded:
    pass


TicketEvent = Take | Resolve | Reopen | WindowEnded


def transition(ticket: Ticket, event: TicketEvent, now: datetime) -> Ticket:
    match event:
        case Take(actor=actor):
            return take(ticket, actor, now)
        case Resolve(actor=actor):
            return resolve(ticket, actor, now)
        case Reopen(actor=actor):
            return reopen(ticket, actor, now)
        case WindowEnded():
            return end_window(ticket, now)


def take(ticket: Ticket, actor: Actor, now: datetime) -> Ticket:
    if actor.role is not Role.AGENT:
        raise TicketPermissionDenied()
    if ticket.status is not TicketStatus.OPEN:
        raise _refuse(ticket.status, "only an open ticket can be taken", TicketNotOpen)
    return replace(
        ticket,
        status=TicketStatus.IN_PROGRESS,
        assignee_id=participant_of(actor),
        updated_at=now,
    )


def resolve(ticket: Ticket, actor: Actor, now: datetime) -> Ticket:
    if actor.role is not Role.AGENT:
        raise TicketPermissionDenied()
    if ticket.status is not TicketStatus.IN_PROGRESS:
        raise _refuse(
            ticket.status,
            "only an in progress ticket can be resolved",
            TicketNotInProgress,
        )
    if ticket.assignee_id != participant_of(actor):
        raise TicketPermissionDenied()
    return replace(
        ticket,
        status=TicketStatus.RESOLVED,
        resolved_at=now,
        updated_at=now,
    )


def reopen(ticket: Ticket, actor: Actor, now: datetime) -> Ticket:
    if actor.role is not Role.CUSTOMER:
        raise TicketPermissionDenied()
    if ticket.status is not TicketStatus.RESOLVED:
        raise _refuse(
            ticket.status, "only a resolved ticket can be reopened", TicketNotResolved
        )
    resolved_at = resolved_at_of(ticket)
    if ticket.owner_id != participant_of(actor):
        raise TicketPermissionDenied()
    if not reopen_window_open(resolved_at, now):
        raise TicketClosed(
            "ticket is resolved; the reopen window ended 7 days after it was resolved"
        )
    return replace(
        ticket,
        status=TicketStatus.OPEN,
        assignee_id=None,
        resolved_at=None,
        updated_at=now,
    )


def end_window(ticket: Ticket, now: datetime) -> Ticket:
    if ticket.status is not TicketStatus.RESOLVED:
        raise _refuse(
            ticket.status, "only a resolved ticket's window can end", TicketNotResolved
        )
    resolved_at = resolved_at_of(ticket)
    if reopen_window_open(resolved_at, now):
        raise TicketTransitionRefused(
            "ticket is resolved; the reopen window has not ended"
        )
    closed_at = reopen_deadline(resolved_at)
    return replace(
        ticket,
        status=TicketStatus.CLOSED,
        closed_at=closed_at,
        updated_at=closed_at,
    )


def ensure_commentable(ticket: Ticket) -> None:
    match ticket.status:
        case TicketStatus.OPEN | TicketStatus.IN_PROGRESS | TicketStatus.RESOLVED:
            return
        case TicketStatus.CLOSED:
            raise TicketClosed(
                "ticket is closed; comments are allowed on open, in_progress, "
                "and resolved tickets"
            )
    raise ValueError(f"unknown ticket status {ticket.status!r}")


def resolved_at_of(ticket: Ticket) -> datetime:
    if ticket.resolved_at is None:
        raise ValueError(f"resolved ticket {ticket.id} has no resolved_at")
    return ticket.resolved_at


def reopen_deadline(resolved_at: datetime) -> datetime:
    return resolved_at + REOPEN_WINDOW


def reopen_window_open(resolved_at: datetime, now: datetime) -> bool:
    return now < reopen_deadline(resolved_at)


def _refuse(
    status: TicketStatus,
    requirement: str,
    refusal: type[TicketTransitionRefused],
) -> TicketTransitionRefused:
    detail = f"ticket is {status.value}; {requirement}"
    match status:
        case TicketStatus.CLOSED:
            return TicketClosed(detail)
        case TicketStatus.OPEN | TicketStatus.IN_PROGRESS | TicketStatus.RESOLVED:
            return refusal(detail)
    raise ValueError(f"unknown ticket status {status!r}")
