import sqlite3
from datetime import datetime

from ticketdesk.infrastructure.database.database import Database
from ticketdesk.repositories.accounts.users import (
    format_timestamp,
    in_write_transaction,
    storage_errors_as_accounts_errors,
)
from ticketdesk.services.accounts.accounts import NewSession

INSERT_SESSION_SQL = "INSERT INTO sessions (token_digest, user_id, created_at, expires_at) VALUES (?, ?, ?, ?)"
DELETE_EXPIRED_SESSIONS_SQL = "DELETE FROM sessions WHERE expires_at <= ?"


class SqliteSessionStore:
    def __init__(self, database: Database) -> None:
        self._database = database

    def start_session(self, session: NewSession, now: datetime) -> None:
        with (
            storage_errors_as_accounts_errors(),
            self._database.connect() as connection,
        ):
            in_write_transaction(
                connection, lambda: purge_expired_then_insert(connection, session, now)
            )


def purge_expired_then_insert(
    connection: sqlite3.Connection, session: NewSession, now: datetime
) -> None:
    connection.execute(DELETE_EXPIRED_SESSIONS_SQL, (format_timestamp(now),))
    connection.execute(
        INSERT_SESSION_SQL,
        (
            session.token_digest,
            session.user_id,
            format_timestamp(session.created_at),
            format_timestamp(session.expires_at),
        ),
    )
