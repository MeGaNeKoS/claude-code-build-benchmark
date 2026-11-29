from dataclasses import dataclass, replace
from datetime import datetime

from ticketdesk.services.accounts.accounts import Actor, Role
from ticketdesk.services.tickets.access import participant_of
from ticketdesk.services.tickets.errors import (
    TicketClosed,
    TicketNotInProgress,
    TicketNotOpen,
    TicketPermissionDenied,
    TicketTransitionRefused,
)
from ticketdesk.services.tickets.tickets import Ticket, TicketStatus


@dataclass(frozen=True)
class Take:
    actor: Actor


@dataclass(frozen=True)
class Resolve:
    actor: Actor


TicketEvent = Take | Resolve


def transition(ticket: Ticket, event: TicketEvent, now: datetime) -> Ticket:
    match event:
        case Take(actor=actor):
            return take(ticket, actor, now)
        case Resolve(actor=actor):
            return resolve(ticket, actor, now)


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


def _refusal_detail(status: TicketStatus, requirement: str) -> str:
    return f"ticket is {status.value}; {requirement}"
