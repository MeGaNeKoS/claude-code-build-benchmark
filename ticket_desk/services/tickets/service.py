import logging
from collections.abc import Callable

from ticket_desk.services.identity.models import Actor
from ticket_desk.services.tickets.errors import TicketClosed, TicketConflict, TicketForbidden, TicketInvalid, TicketNotFound, TicketRowInvalid
from ticket_desk.services.tickets.models import Comment, CommentPage, Ticket, TicketPage, TicketStatus
from ticket_desk.services.tickets.store import TicketStore
from ticket_desk.services.tickets.transitions import REOPEN_WINDOW_MS, TicketAction, transition_ticket


logger = logging.getLogger("ticket_desk.tickets")
DUE_BATCH_SIZE = 100
MAX_BAD_TICKETS = 10000


class TicketService:
    def __init__(self, store: TicketStore, clock: Callable[[], int], new_id: Callable[[], str]):
        self.store = store
        self.clock = clock
        self.new_id = new_id
        self.bad_ticket_attempts: dict[str, int] = {}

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
                now = self.clock()
                projected = transition_ticket(existing, None, TicketAction.CLOSE_DUE, now).ticket
                return projected, True
            now = self.clock()
            ticket = Ticket(self.new_id(), actor.id, None, title, description, TicketStatus.OPEN, now, now, None, None)
            transaction.insert_ticket(ticket, key)
            return ticket, False

    def ticket(self, actor: Actor, ticket_id: str) -> Ticket:
        ticket = self.store.ticket(ticket_id, self.owner_scope(actor))
        if ticket is None:
            raise TicketNotFound()
        return transition_ticket(ticket, None, TicketAction.CLOSE_DUE, self.clock()).ticket

    def ticket_page(self, actor: Actor, count: int, after: tuple[int, str] | None) -> TicketPage:
        now = self.clock()
        items = self.store.tickets(self.owner_scope(actor), after, count + 1)
        projected = [transition_ticket(ticket, None, TicketAction.CLOSE_DUE, now).ticket for ticket in items]
        return TicketPage(projected[:count], len(projected) > count)

    def create_comment(self, actor: Actor, ticket_id: str, key: str, body: str) -> tuple[Comment, bool]:
        if actor.role not in ("customer", "agent"):
            raise TicketForbidden()
        body = self.normalize_text(body, 5000)
        result = None
        replayed = False
        failure = None
        with self.store.write() as transaction:
            ticket = transaction.visible_ticket(ticket_id, self.owner_scope(actor))
            if ticket is None:
                raise TicketNotFound()
            now = self.clock()
            projection = transition_ticket(ticket, None, TicketAction.CLOSE_DUE, now)
            if projection.changed:
                transaction.update_ticket(projection.ticket)
            existing = transaction.comment_by_key(actor.id, key)
            if existing is not None:
                if existing.ticket_id != ticket_id or existing.body != body:
                    failure = TicketConflict()
                else:
                    result = existing
                    replayed = True
            elif projection.ticket.status is TicketStatus.CLOSED:
                failure = TicketClosed()
            else:
                result = Comment(self.new_id(), ticket_id, actor.id, body, now)
                transaction.insert_comment(result, key)
        if failure is not None:
            raise failure
        return result, replayed

    def transition(self, actor: Actor, ticket_id: str, action: TicketAction) -> Ticket:
        failure_code = None
        updated = None
        with self.store.write() as transaction:
            current = transaction.visible_ticket(ticket_id, self.owner_scope(actor))
            if current is None:
                raise TicketNotFound()
            outcome = transition_ticket(current, actor, action, self.clock())
            if outcome.changed:
                transaction.update_ticket(outcome.ticket)
            failure_code = outcome.error_code
            updated = outcome.ticket
        if failure_code is not None:
            self.raise_transition_error(failure_code)
        return updated

    def raise_transition_error(self, code: str) -> None:
        if code == "permission_required":
            raise TicketForbidden()
        if code == "ticket_closed":
            raise TicketClosed()
        if code == "reopen_window_expired":
            raise TicketConflict(code)
        if code in ("ticket_already_taken", "ticket_invalid_state"):
            raise TicketConflict(code)
        raise TicketInvalid()

    def comment_page(self, actor: Actor, ticket_id: str, count: int, after: tuple[int, str] | None) -> CommentPage:
        self.ticket(actor, ticket_id)
        items = self.store.comments(ticket_id, self.owner_scope(actor), after, count + 1)
        return CommentPage(items[:count], len(items) > count)

    def close_due_ticket(self, ticket_id: str) -> bool:
        with self.store.write() as transaction:
            current = transaction.visible_ticket(ticket_id, None)
            if current is None:
                return False
            outcome = transition_ticket(current, None, TicketAction.CLOSE_DUE, self.clock())
            if outcome.changed:
                transaction.update_ticket(outcome.ticket)
            return outcome.changed

    def maintain_due_tickets(self) -> int:
        candidates = self.store.due_ticket_ids(self.clock() - REOPEN_WINDOW_MS, DUE_BATCH_SIZE)
        closed_count = 0
        for ticket_id in candidates:
            if self.bad_ticket_attempts.get(ticket_id, 0) >= 3:
                continue
            try:
                if self.close_due_ticket(ticket_id):
                    closed_count += 1
                self.bad_ticket_attempts.pop(ticket_id, None)
            except TicketRowInvalid:
                attempts = self.bad_ticket_attempts.get(ticket_id, 0)
                if ticket_id not in self.bad_ticket_attempts and len(self.bad_ticket_attempts) >= MAX_BAD_TICKETS:
                    logger.error("ticket_row_repair_required", extra={"ticket_id": ticket_id, "reason": "failure_table_full"})
                    continue
                attempts += 1
                self.bad_ticket_attempts[ticket_id] = attempts
                logger.warning("ticket_row_invalid", extra={"ticket_id": ticket_id, "attempt": attempts})
                if attempts == 3:
                    logger.error("ticket_row_repair_required", extra={"ticket_id": ticket_id, "attempt": attempts})
        return closed_count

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
