from dataclasses import dataclass, replace
from datetime import datetime

from ticketdesk.services.accounts.accounts import Actor, Role
from ticketdesk.services.tickets.access import participant_of
from ticketdesk.services.tickets.errors import (
    TicketClosed,
    TicketNotOpen,
    TicketPermissionDenied,
    TicketTransitionRefused,
)
from ticketdesk.services.tickets.tickets import Ticket, TicketStatus


@dataclass(frozen=True)
class Take:
    actor: Actor


TicketEvent = Take


def transition(ticket: Ticket, event: TicketEvent, now: datetime) -> Ticket:
    match event:
        case Take(actor=actor):
            return take(ticket, actor, now)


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


def refuse_take(status: TicketStatus) -> TicketTransitionRefused:
    detail = f"ticket is {status.value}; only an open ticket can be taken"
    match status:
        case TicketStatus.CLOSED:
            return TicketClosed(detail)
        case TicketStatus.OPEN | TicketStatus.IN_PROGRESS | TicketStatus.RESOLVED:
            return TicketNotOpen(detail)
    raise ValueError(f"unknown ticket status {status!r}")
