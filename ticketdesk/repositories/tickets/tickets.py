import sqlite3
from collections.abc import Iterator
from contextlib import contextmanager
from datetime import datetime

from ticketdesk.infrastructure.database.database import (
    Database,
    is_storage_unavailable,
    write_transaction,
)
from ticketdesk.infrastructure.database.timestamps import (
    format_optional_timestamp,
    format_timestamp,
    parse_timestamp,
)
from ticketdesk.repositories.tickets.comments import insert_comment, select_comment_page
from ticketdesk.services.tickets.errors import TicketsStorageUnavailable
from ticketdesk.services.tickets.lifecycle import REOPEN_WINDOW
from ticketdesk.services.tickets.ports import TicketWork
from ticketdesk.services.tickets.tickets import (
    Comment,
    CommentPage,
    CommentPageRequest,
    NewComment,
    NewTicket,
    PageRequest,
    ParticipantId,
    Ticket,
    TicketDescription,
    TicketId,
    TicketPage,
    TicketStatus,
    TicketTitle,
)

TICKET_COLUMNS = (
    "id, owner_id, assignee_id, title, description, status, "
    "created_at, updated_at, resolved_at, closed_at"
)
INSERT_TICKET_SQL = (
    "INSERT INTO tickets (owner_id, title, description, status, created_at, updated_at) "
    "VALUES (?, ?, ?, ?, ?, ?) "
    f"RETURNING {TICKET_COLUMNS}"
)
SELECT_TICKET_BY_ID_SQL = f"SELECT {TICKET_COLUMNS} FROM tickets WHERE id = ?"
SELECT_RESOLVED_DUE_TO_CLOSE_SQL = (
    f"SELECT {TICKET_COLUMNS} FROM tickets "
    "WHERE status = ? AND resolved_at <= ? ORDER BY id"
)
SELECT_TICKET_PAGE_SQL = (
    f"SELECT {TICKET_COLUMNS} FROM tickets "
    "WHERE (? IS NULL OR owner_id = ?) AND (? IS NULL OR id < ?) "
    "ORDER BY id DESC LIMIT ?"
)
UPDATE_TICKET_STATE_SQL = (
    "UPDATE tickets SET status = ?, assignee_id = ?, updated_at = ?, "
    "resolved_at = ?, closed_at = ? WHERE id = ? AND status = ?"
)
EXTRA_ROW_FOR_NEXT_CURSOR = 1

TicketRow = tuple[int, int, int | None, str, str, str, str, str, str | None, str | None]


class SqliteTicketRepository:
    def __init__(self, database: Database) -> None:
        self._database = database

    @contextmanager
    def unit_of_work(self) -> Iterator[TicketWork]:
        with (
            storage_errors_as_tickets_errors(),
            write_transaction(self._database) as connection,
        ):
            yield SqliteTicketWork(connection)


class SqliteTicketWork:
    def __init__(self, connection: sqlite3.Connection) -> None:
        self._connection = connection

    def add_ticket(self, new_ticket: NewTicket) -> Ticket:
        created_at = format_timestamp(new_ticket.created_at)
        row: TicketRow = self._connection.execute(
            INSERT_TICKET_SQL,
            (
                new_ticket.owner_id,
                new_ticket.title.value,
                new_ticket.description.value,
                TicketStatus.OPEN.value,
                created_at,
                created_at,
            ),
        ).fetchone()
        return ticket_from_row(row)

    def find_ticket(self, ticket_id: TicketId) -> Ticket | None:
        row: TicketRow | None = self._connection.execute(
            SELECT_TICKET_BY_ID_SQL, (ticket_id,)
        ).fetchone()
        return None if row is None else ticket_from_row(row)

    def list_tickets(
        self, owner_id: ParticipantId | None, page: PageRequest
    ) -> TicketPage:
        rows: list[TicketRow] = self._connection.execute(
            SELECT_TICKET_PAGE_SQL,
            (
                owner_id,
                owner_id,
                page.cursor,
                page.cursor,
                page.limit + EXTRA_ROW_FOR_NEXT_CURSOR,
            ),
        ).fetchall()
        tickets = [ticket_from_row(row) for row in rows[: page.limit]]
        has_more = len(rows) > page.limit
        return TicketPage(
            tickets=tickets,
            next_cursor=tickets[-1].id if has_more else None,
        )

    def save_change(self, before: Ticket, after: Ticket) -> bool:
        cursor = self._connection.execute(
            UPDATE_TICKET_STATE_SQL,
            (
                after.status.value,
                after.assignee_id,
                format_timestamp(after.updated_at),
                format_optional_timestamp(after.resolved_at),
                format_optional_timestamp(after.closed_at),
                after.id,
                before.status.value,
            ),
        )
        return cursor.rowcount == 1

    def resolved_due_to_close(self, now: datetime) -> list[Ticket]:
        cutoff = format_timestamp(now - REOPEN_WINDOW)
        rows: list[TicketRow] = self._connection.execute(
            SELECT_RESOLVED_DUE_TO_CLOSE_SQL, (TicketStatus.RESOLVED.value, cutoff)
        ).fetchall()
        return [ticket_from_row(row) for row in rows]

    def add_comment(self, new_comment: NewComment) -> Comment:
        return insert_comment(self._connection, new_comment)

    def list_comments(
        self, ticket_id: TicketId, page: CommentPageRequest
    ) -> CommentPage:
        return select_comment_page(self._connection, ticket_id, page)


@contextmanager
def storage_errors_as_tickets_errors() -> Iterator[None]:
    try:
        yield
    except sqlite3.Error as error:
        if is_storage_unavailable(error):
            raise TicketsStorageUnavailable() from error
        raise


def ticket_from_row(row: TicketRow) -> Ticket:
    (
        ticket_id,
        owner_id,
        assignee_id,
        title,
        description,
        status,
        created_at,
        updated_at,
        resolved_at,
        closed_at,
    ) = row
    return Ticket(
        id=TicketId(ticket_id),
        owner_id=ParticipantId(owner_id),
        assignee_id=None if assignee_id is None else ParticipantId(assignee_id),
        title=TicketTitle(title),
        description=TicketDescription(description),
        status=TicketStatus(status),
        created_at=parse_timestamp(created_at),
        updated_at=parse_timestamp(updated_at),
        resolved_at=optional_timestamp(resolved_at),
        closed_at=optional_timestamp(closed_at),
    )


def optional_timestamp(text: str | None) -> datetime | None:
    return None if text is None else parse_timestamp(text)
