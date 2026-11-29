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


TicketEvent = Take | Resolve | Reopen


def transition(ticket: Ticket, event: TicketEvent, now: datetime) -> Ticket:
    match event:
        case Take(actor=actor):
            return take(ticket, actor, now)
        case Resolve(actor=actor):
            return resolve(ticket, actor, now)
        case Reopen(actor=actor):
            return reopen(ticket, actor, now)


def take(ticket: Ticket, actor: Actor, now: datetime) -> Ticket:
    if actor.role is not Role.AGENT:
        raise TicketPermissionDenied()
    if ticket.status is not TicketStatus.OPEN:
        raise refuse_take(ticket.status)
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
        raise refuse_resolve(ticket.status)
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
        raise refuse_reopen(ticket.status)
    if ticket.resolved_at is None:
        raise ValueError(f"resolved ticket {ticket.id} has no resolved_at")
    if ticket.owner_id != participant_of(actor):
        raise TicketPermissionDenied()
    if not reopen_window_open(ticket.resolved_at, now):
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


def reopen_deadline(resolved_at: datetime) -> datetime:
    return resolved_at + REOPEN_WINDOW


def reopen_window_open(resolved_at: datetime, now: datetime) -> bool:
    return now < reopen_deadline(resolved_at)


def refuse_take(status: TicketStatus) -> TicketTransitionRefused:
    detail = _refusal_detail(status, "only an open ticket can be taken")
    match status:
        case TicketStatus.CLOSED:
            return TicketClosed(detail)
        case TicketStatus.OPEN | TicketStatus.IN_PROGRESS | TicketStatus.RESOLVED:
            return TicketNotOpen(detail)
    raise ValueError(f"unknown ticket status {status!r}")


def refuse_resolve(status: TicketStatus) -> TicketTransitionRefused:
    detail = _refusal_detail(status, "only an in progress ticket can be resolved")
    match status:
        case TicketStatus.CLOSED:
            return TicketClosed(detail)
        case TicketStatus.OPEN | TicketStatus.IN_PROGRESS | TicketStatus.RESOLVED:
            return TicketNotInProgress(detail)
    raise ValueError(f"unknown ticket status {status!r}")


def refuse_reopen(status: TicketStatus) -> TicketTransitionRefused:
    detail = _refusal_detail(status, "only a resolved ticket can be reopened")
    match status:
        case TicketStatus.CLOSED:
            return TicketClosed(detail)
        case TicketStatus.OPEN | TicketStatus.IN_PROGRESS | TicketStatus.RESOLVED:
            return TicketNotResolved(detail)
    raise ValueError(f"unknown ticket status {status!r}")


def _refusal_detail(status: TicketStatus, requirement: str) -> str:
    return f"ticket is {status.value}; {requirement}"
