from contextlib import AbstractContextManager
from typing import Protocol

from ticketdesk.services.tickets.tickets import (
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
