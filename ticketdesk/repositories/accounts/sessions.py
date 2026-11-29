import sqlite3
from datetime import datetime

from ticketdesk.infrastructure.database.database import Database, write_transaction
from ticketdesk.infrastructure.database.timestamps import (
    format_timestamp,
    parse_timestamp,
)
from ticketdesk.repositories.accounts.users import (
    storage_errors_as_accounts_errors,
)
from ticketdesk.services.accounts.accounts import (
    NewSession,
    Role,
    SessionRecord,
    TokenDigest,
    UserId,
)

INSERT_SESSION_SQL = "INSERT INTO sessions (token_digest, user_id, created_at, expires_at) VALUES (?, ?, ?, ?)"
DELETE_EXPIRED_SESSIONS_SQL = "DELETE FROM sessions WHERE expires_at <= ?"
SELECT_SESSION_BY_DIGEST_SQL = (
    "SELECT sessions.user_id, users.role, sessions.expires_at "
    "FROM sessions JOIN users ON users.id = sessions.user_id "
    "WHERE sessions.token_digest = ?"
)

SessionRow = tuple[int, str, str]


class SqliteSessionStore:
    def __init__(self, database: Database) -> None:
        self._database = database

    def start_session(self, session: NewSession, now: datetime) -> None:
        with (
            storage_errors_as_accounts_errors(),
            write_transaction(self._database) as connection,
        ):
            purge_expired_then_insert(connection, session, now)

    def find_session(self, digest: TokenDigest) -> SessionRecord | None:
        with (
            storage_errors_as_accounts_errors(),
            self._database.connect() as connection,
        ):
            row: SessionRow | None = connection.execute(
                SELECT_SESSION_BY_DIGEST_SQL, (digest,)
            ).fetchone()
        return None if row is None else session_from_row(row)


def session_from_row(row: SessionRow) -> SessionRecord:
    user_id, role, expires_at = row
    return SessionRecord(
        user_id=UserId(user_id),
        role=Role(role),
        expires_at=parse_timestamp(expires_at),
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
