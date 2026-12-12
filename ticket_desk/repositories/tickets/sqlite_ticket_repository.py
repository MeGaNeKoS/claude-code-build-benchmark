from contextlib import contextmanager
import sqlite3
from typing import Iterator

from ticket_desk.infrastructure.database.sqlite_database import SQLiteDatabase
from ticket_desk.services.tickets.errors import TicketRowInvalid
from ticket_desk.services.tickets.models import Comment, Ticket, TicketStatus


class SQLiteTicketWrite:
    def __init__(self, connection: sqlite3.Connection):
        self.connection = connection

    def ticket_by_key(self, owner_id: str, key: str) -> Ticket | None:
        row = self.connection.execute("SELECT * FROM tickets WHERE owner_id=? AND creation_key=?", (owner_id, key)).fetchone()
        return ticket_from_row(row) if row is not None else None

    def visible_ticket(self, ticket_id: str, owner_id: str | None) -> Ticket | None:
        if owner_id is None:
            row = self.connection.execute("SELECT * FROM tickets WHERE id=?", (ticket_id,)).fetchone()
        else:
            row = self.connection.execute("SELECT * FROM tickets WHERE id=? AND owner_id=?", (ticket_id, owner_id)).fetchone()
        return ticket_from_row(row) if row is not None else None

    def comment_by_key(self, author_id: str, key: str) -> Comment | None:
        row = self.connection.execute("SELECT * FROM comments WHERE author_id=? AND creation_key=?", (author_id, key)).fetchone()
        return comment_from_row(row) if row is not None else None

    def insert_ticket(self, ticket: Ticket, key: str) -> None:
        self.connection.execute("INSERT INTO tickets(id,owner_id,assignee_id,title,description,status,created_at,updated_at,resolved_at,closed_at,creation_key) VALUES(?,?,NULL,?,?,'open',?,?,NULL,NULL,?)", (ticket.id, ticket.owner_id, ticket.title, ticket.description, ticket.created_at, ticket.updated_at, key))

    def update_ticket(self, ticket: Ticket) -> None:
        self.connection.execute("UPDATE tickets SET assignee_id=?,status=?,updated_at=?,resolved_at=?,closed_at=? WHERE id=?", (ticket.assignee_id, ticket.status.value, ticket.updated_at, ticket.resolved_at, ticket.closed_at, ticket.id))

    def insert_comment(self, comment: Comment, key: str) -> None:
        self.connection.execute("INSERT INTO comments(id,ticket_id,author_id,body,created_at,creation_key) VALUES(?,?,?,?,?,?)", (comment.id, comment.ticket_id, comment.author_id, comment.body, comment.created_at, key))


class SQLiteTicketRepository:
    def __init__(self, database: SQLiteDatabase):
        self.database = database

    @contextmanager
    def write(self) -> Iterator[SQLiteTicketWrite]:
        with self.database.write() as connection:
            yield SQLiteTicketWrite(connection)

    def ticket(self, ticket_id: str, owner_id: str | None) -> Ticket | None:
        connection = self.database.connect()
        try:
            transaction = SQLiteTicketWrite(connection)
            return transaction.visible_ticket(ticket_id, owner_id)
        finally:
            connection.close()

    def tickets(self, owner_id: str | None, after: tuple[int, str] | None, count: int) -> list[Ticket]:
        connection = self.database.connect()
        try:
            conditions = []
            values: list[object] = []
            if owner_id is not None:
                conditions.append("owner_id=?")
                values.append(owner_id)
            if after is not None:
                conditions.append("(created_at < ? OR (created_at = ? AND id < ?))")
                values.extend((after[0], after[0], after[1]))
            where = " WHERE " + " AND ".join(conditions) if conditions else ""
            rows = connection.execute("SELECT * FROM tickets" + where + " ORDER BY created_at DESC,id DESC LIMIT ?", (*values, count)).fetchall()
            return [ticket_from_row(row) for row in rows]
        finally:
            connection.close()

    def comments(self, ticket_id: str, owner_id: str | None, after: tuple[int, str] | None, count: int) -> list[Comment]:
        connection = self.database.connect()
        try:
            conditions = ["ticket_id=?"]
            values: list[object] = [ticket_id]
            if owner_id is not None:
                conditions.append("EXISTS(SELECT 1 FROM tickets t WHERE t.id=comments.ticket_id AND t.owner_id=?)")
                values.append(owner_id)
            if after is not None:
                conditions.append("(created_at > ? OR (created_at = ? AND id > ?))")
                values.extend((after[0], after[0], after[1]))
            rows = connection.execute("SELECT * FROM comments WHERE " + " AND ".join(conditions) + " ORDER BY created_at,id LIMIT ?", (*values, count)).fetchall()
            return [comment_from_row(row) for row in rows]
        finally:
            connection.close()

    def due_ticket_ids(self, resolved_at_or_before: int, count: int) -> list[str]:
        connection = self.database.connect()
        try:
            rows = connection.execute("SELECT id FROM tickets WHERE status='resolved' AND resolved_at<=? ORDER BY resolved_at,id LIMIT ?", (resolved_at_or_before, count)).fetchall()
            return [row[0] for row in rows]
        finally:
            connection.close()


def ticket_from_row(row: sqlite3.Row) -> Ticket:
    try:
        status = TicketStatus(row["status"])
        timestamp_values = (row["created_at"], row["updated_at"])
        if any(not isinstance(value, int) for value in timestamp_values):
            raise ValueError("invalid timestamp")
        if row["resolved_at"] is not None and not isinstance(row["resolved_at"], int):
            raise ValueError("invalid resolved time")
        if row["closed_at"] is not None and not isinstance(row["closed_at"], int):
            raise ValueError("invalid closed time")
        valid_lifecycle = {
            TicketStatus.OPEN: row["assignee_id"] is None and row["resolved_at"] is None and row["closed_at"] is None,
            TicketStatus.IN_PROGRESS: row["assignee_id"] is not None and row["resolved_at"] is None and row["closed_at"] is None,
            TicketStatus.RESOLVED: row["assignee_id"] is not None and row["resolved_at"] is not None and row["closed_at"] is None,
            TicketStatus.CLOSED: row["assignee_id"] is None and row["resolved_at"] is None and row["closed_at"] is not None,
        }
        if not valid_lifecycle[status]:
            raise ValueError("invalid lifecycle")
        return Ticket(row["id"], row["owner_id"], row["assignee_id"], row["title"], row["description"], status, row["created_at"], row["updated_at"], row["resolved_at"], row["closed_at"])
    except (TypeError, ValueError) as error:
        raise TicketRowInvalid() from error


def comment_from_row(row: sqlite3.Row) -> Comment:
    return Comment(row["id"], row["ticket_id"], row["author_id"], row["body"], row["created_at"])

