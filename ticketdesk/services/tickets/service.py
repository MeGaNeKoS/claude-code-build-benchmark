from collections.abc import Iterator
from contextlib import contextmanager
from datetime import datetime

from ticketdesk.pkg.clock.clock import Clock
from ticketdesk.services.accounts.accounts import Actor
from ticketdesk.services.tickets.access import (
    listed_owner,
    may_open_ticket,
    may_see_ticket,
    participant_of,
)
from ticketdesk.services.tickets.errors import (
    TicketChangeNotSaved,
    TicketNotFound,
    TicketPermissionDenied,
)
from ticketdesk.services.tickets.lifecycle import (
    Reopen,
    Resolve,
    Take,
    TicketEvent,
    WindowEnded,
    ensure_commentable,
    transition,
)
from ticketdesk.services.tickets.ports import TicketRepository, TicketWork
from ticketdesk.services.tickets.tickets import (
    Comment,
    CommentBody,
    CommentPage,
    CommentPageRequest,
    NewComment,
    NewTicket,
    PageRequest,
    Ticket,
    TicketDescription,
    TicketId,
    TicketPage,
    TicketTitle,
)


class TicketService:
    def __init__(self, tickets: TicketRepository, clock: Clock) -> None:
        self._tickets = tickets
        self._clock = clock

    def open_ticket(
        self, actor: Actor, title: TicketTitle, description: TicketDescription
    ) -> Ticket:
        if not may_open_ticket(actor):
            raise TicketPermissionDenied()
        now = self._clock.now()
        new_ticket = NewTicket(
            owner_id=participant_of(actor),
            title=title,
            description=description,
            created_at=now,
        )
        with self._open_work(now) as work:
            return work.add_ticket(new_ticket)

    def get_ticket(self, actor: Actor, ticket_id: TicketId) -> Ticket:
        with self._open_work(self._clock.now()) as work:
            return _visible_ticket(work, actor, ticket_id)

    def list_tickets(self, actor: Actor, page: PageRequest) -> TicketPage:
        with self._open_work(self._clock.now()) as work:
            return work.list_tickets(listed_owner(actor), page)

    def take_ticket(self, actor: Actor, ticket_id: TicketId) -> Ticket:
        return self._change_ticket(actor, ticket_id, Take(actor))

    def resolve_ticket(self, actor: Actor, ticket_id: TicketId) -> Ticket:
        return self._change_ticket(actor, ticket_id, Resolve(actor))

    def reopen_ticket(self, actor: Actor, ticket_id: TicketId) -> Ticket:
        return self._change_ticket(actor, ticket_id, Reopen(actor))

    def _change_ticket(
        self, actor: Actor, ticket_id: TicketId, event: TicketEvent
    ) -> Ticket:
        now = self._clock.now()
        with self._open_work(now) as work:
            ticket = _visible_ticket(work, actor, ticket_id)
            changed = transition(ticket, event, now)
            if work.save_change(ticket, changed):
                return changed
            current = _visible_ticket(work, actor, ticket_id)
            changed = transition(current, event, now)
            if not work.save_change(current, changed):
                raise TicketChangeNotSaved()
            return changed

    def add_comment(
        self, actor: Actor, ticket_id: TicketId, body: CommentBody
    ) -> Comment:
        now = self._clock.now()
        with self._open_work(now) as work:
            ensure_commentable(_visible_ticket(work, actor, ticket_id))
            return work.add_comment(
                NewComment(
                    ticket_id=ticket_id,
                    author_id=participant_of(actor),
                    body=body,
                    created_at=now,
                )
            )

    def list_comments(
        self, actor: Actor, ticket_id: TicketId, page: CommentPageRequest
    ) -> CommentPage:
        with self._open_work(self._clock.now()) as work:
            _visible_ticket(work, actor, ticket_id)
            return work.list_comments(ticket_id, page)

    @contextmanager
    def _open_work(self, now: datetime) -> Iterator[TicketWork]:
        with self._tickets.unit_of_work() as work:
            self._close_ended_windows(work, now)
            yield work

    def _close_ended_windows(self, work: TicketWork, now: datetime) -> None:
        for ticket in work.resolved_due_to_close(now):
            closed = transition(ticket, WindowEnded(), now)
            if not work.save_change(ticket, closed):
                raise TicketChangeNotSaved()


def _visible_ticket(work: TicketWork, actor: Actor, ticket_id: TicketId) -> Ticket:
    ticket = work.find_ticket(ticket_id)
    if ticket is None or not may_see_ticket(actor, ticket):
        raise TicketNotFound()
    return ticket
