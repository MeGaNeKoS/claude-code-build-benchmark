from dataclasses import dataclass
from enum import StrEnum

from ticket_desk.services.identity.models import Actor
from ticket_desk.services.tickets.models import Ticket, TicketStatus


REOPEN_WINDOW_MS = 604800000


class TicketAction(StrEnum):
    TAKE = "take"
    RESOLVE = "resolve"
    REOPEN = "reopen"
    CLOSE_DUE = "close_due"


@dataclass(frozen=True)
class TicketTransition:
    ticket: Ticket
    error_code: str | None
    changed: bool


def transition_ticket(ticket: Ticket, actor: Actor | None, action: TicketAction, now: int) -> TicketTransition:
    if action is TicketAction.CLOSE_DUE:
        if ticket.status is not TicketStatus.RESOLVED or ticket.resolved_at is None:
            return TicketTransition(ticket, None, False)
        cutoff = ticket.resolved_at + REOPEN_WINDOW_MS
        if now < cutoff:
            return TicketTransition(ticket, None, False)
        closed = Ticket(ticket.id, ticket.owner_id, None, ticket.title, ticket.description, TicketStatus.CLOSED, ticket.created_at, cutoff, None, cutoff)
        return TicketTransition(closed, None, True)
    if ticket.status is TicketStatus.RESOLVED and ticket.resolved_at is not None and now >= ticket.resolved_at + REOPEN_WINDOW_MS:
        closure = transition_ticket(ticket, None, TicketAction.CLOSE_DUE, now)
        error_code = "reopen_window_expired" if action is TicketAction.REOPEN else "ticket_closed"
        return TicketTransition(closure.ticket, error_code, closure.changed)
    if ticket.status is TicketStatus.CLOSED:
        return TicketTransition(ticket, "ticket_closed", False)
    if action is TicketAction.TAKE:
        if actor is None or actor.role != "agent":
            return TicketTransition(ticket, "permission_required", False)
        if ticket.status is not TicketStatus.OPEN:
            code = "ticket_already_taken" if ticket.status is TicketStatus.IN_PROGRESS else "ticket_invalid_state"
            return TicketTransition(ticket, code, False)
        updated = Ticket(ticket.id, ticket.owner_id, actor.id, ticket.title, ticket.description, TicketStatus.IN_PROGRESS, ticket.created_at, now, None, None)
        return TicketTransition(updated, None, True)
    if action is TicketAction.RESOLVE:
        if actor is None or actor.role != "agent":
            return TicketTransition(ticket, "permission_required", False)
        if ticket.status is not TicketStatus.IN_PROGRESS:
            return TicketTransition(ticket, "ticket_invalid_state", False)
        if ticket.assignee_id != actor.id:
            return TicketTransition(ticket, "permission_required", False)
        updated = Ticket(ticket.id, ticket.owner_id, actor.id, ticket.title, ticket.description, TicketStatus.RESOLVED, ticket.created_at, now, now, None)
        return TicketTransition(updated, None, True)
    if action is TicketAction.REOPEN:
        if actor is None or actor.role != "customer":
            return TicketTransition(ticket, "permission_required", False)
        if ticket.owner_id != actor.id:
            return TicketTransition(ticket, "permission_required", False)
        if ticket.status is not TicketStatus.RESOLVED:
            return TicketTransition(ticket, "ticket_invalid_state", False)
        updated = Ticket(ticket.id, ticket.owner_id, None, ticket.title, ticket.description, TicketStatus.OPEN, ticket.created_at, now, None, None)
        return TicketTransition(updated, None, True)
    return TicketTransition(ticket, "request_invalid", False)
