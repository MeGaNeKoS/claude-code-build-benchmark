from collections.abc import Callable

from ticket_desk.services.identity.models import Actor
from ticket_desk.services.tickets.errors import TicketClosed, TicketConflict, TicketForbidden, TicketInvalid, TicketNotFound
from ticket_desk.services.tickets.models import Comment, CommentPage, Ticket, TicketPage
from ticket_desk.services.tickets.store import TicketStore


class TicketService:
    def __init__(self, store: TicketStore, clock: Callable[[], int], new_id: Callable[[], str]):
        self.store = store
        self.clock = clock
        self.new_id = new_id

    def create_ticket(self, actor: Actor, key: str, title: str, description: str) -> tuple[Ticket, bool]:
        if actor.role != "customer":
            raise TicketForbidden()
        title = self.normalize_text(title, 200)
        description = self.normalize_text(description, 5000)
        with self.store.write() as transaction:
            existing = transaction.ticket_by_key(actor.id, key)
            if existing is not None:
                if existing.title != title or existing.description != description:
                    raise TicketConflict()
                return existing, True
            now = self.clock()
            ticket = Ticket(self.new_id(), actor.id, None, title, description, "open", now, now, None, None)
            transaction.insert_ticket(ticket, key)
            return ticket, False

    def ticket(self, actor: Actor, ticket_id: str) -> Ticket:
        ticket = self.store.ticket(ticket_id, self.owner_scope(actor))
        if ticket is None:
            raise TicketNotFound()
        return ticket

    def ticket_page(self, actor: Actor, count: int, after: tuple[int, str] | None) -> TicketPage:
        items = self.store.tickets(self.owner_scope(actor), after, count + 1)
        return TicketPage(items[:count], len(items) > count)

    def create_comment(self, actor: Actor, ticket_id: str, key: str, body: str) -> tuple[Comment, bool]:
        if actor.role not in ("customer", "agent"):
            raise TicketForbidden()
        body = self.normalize_text(body, 5000)
        with self.store.write() as transaction:
            ticket = transaction.visible_ticket(ticket_id, self.owner_scope(actor))
            if ticket is None:
                raise TicketNotFound()
            existing = transaction.comment_by_key(actor.id, key)
            if existing is not None:
                if existing.ticket_id != ticket_id or existing.body != body:
                    raise TicketConflict()
                return existing, True
            if ticket.status == "closed":
                raise TicketClosed()
            comment = Comment(self.new_id(), ticket_id, actor.id, body, self.clock())
            transaction.insert_comment(comment, key)
            return comment, False

    def comment_page(self, actor: Actor, ticket_id: str, count: int, after: tuple[int, str] | None) -> CommentPage:
        self.ticket(actor, ticket_id)
        items = self.store.comments(ticket_id, self.owner_scope(actor), after, count + 1)
        return CommentPage(items[:count], len(items) > count)

    def owner_scope(self, actor: Actor) -> str | None:
        if actor.role == "customer":
            return actor.id
        if actor.role == "agent":
            return None
        raise TicketForbidden()

    def normalize_text(self, value: str, maximum: int) -> str:
        normalized = value.strip()
        if not 1 <= len(normalized) <= maximum or any(ord(character) == 0 or 0xD800 <= ord(character) <= 0xDFFF for character in normalized):
            raise TicketInvalid()
        return normalized
