from contextlib import AbstractContextManager
from datetime import datetime
from typing import Protocol

from ticketdesk.services.tickets.tickets import (
    Comment,
    CommentPage,
    CommentPageRequest,
    NewComment,
    NewTicket,
    PageRequest,
    ParticipantId,
    Ticket,
    TicketId,
    TicketPage,
)


class TicketRepository(Protocol):
    def unit_of_work(self) -> AbstractContextManager["TicketWork"]: ...


class TicketWork(Protocol):
    def add_ticket(self, new_ticket: NewTicket) -> Ticket: ...

    def find_ticket(self, ticket_id: TicketId) -> Ticket | None: ...

    def list_tickets(
        self, owner_id: ParticipantId | None, page: PageRequest
    ) -> TicketPage: ...

    def add_comment(self, new_comment: NewComment) -> Comment: ...

    def list_comments(
        self, ticket_id: TicketId, page: CommentPageRequest
    ) -> CommentPage: ...

    def save_change(self, before: Ticket, after: Ticket) -> bool: ...

    def resolved_due_to_close(self, now: datetime) -> list[Ticket]: ...
