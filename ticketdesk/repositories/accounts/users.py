import sqlite3
from datetime import UTC, datetime

from ticketdesk.infrastructure.database.database import Database, is_storage_unavailable
from ticketdesk.services.accounts.accounts import (
    EmailAddress,
    NewUser,
    Role,
    User,
    UserId,
)
from ticketdesk.services.accounts.errors import AccountsStorageUnavailable, EmailTaken

TIMESTAMP_FORMAT = "%Y-%m-%dT%H:%M:%SZ"
BEGIN_WRITE_SQL = "BEGIN IMMEDIATE"
COMMIT_SQL = "COMMIT"
ROLLBACK_SQL = "ROLLBACK"
INSERT_USER_SQL = "INSERT INTO users (email, password_hash, role, created_at) VALUES (?, ?, ?, ?)"
SELECT_USER_BY_EMAIL_SQL = "SELECT id, email, role, created_at FROM users WHERE email = ?"

UserRow = tuple[int, str, str, str]


class SqliteUserStore:
    def __init__(self, database: Database) -> None:
        self._database = database

    def add_user(self, new_user: NewUser) -> User:
        try:
            with self._database.connect() as connection:
                return insert_user(connection, new_user)
        except sqlite3.Error as error:
            if is_storage_unavailable(error):
                raise AccountsStorageUnavailable() from error
            raise


def insert_user(connection: sqlite3.Connection, new_user: NewUser) -> User:
    connection.execute(BEGIN_WRITE_SQL)
    try:
        write_user_row(connection, new_user)
        row: UserRow = connection.execute(SELECT_USER_BY_EMAIL_SQL, (new_user.email.value,)).fetchone()
    except Exception:
        connection.execute(ROLLBACK_SQL)
        raise
    connection.execute(COMMIT_SQL)
    return user_from_row(row)


def write_user_row(connection: sqlite3.Connection, new_user: NewUser) -> None:
    try:
        connection.execute(
            INSERT_USER_SQL,
            (
                new_user.email.value,
                new_user.password_hash,
                new_user.role.value,
                format_timestamp(new_user.created_at),
            ),
        )
    except sqlite3.IntegrityError as error:
        if error.sqlite_errorcode == sqlite3.SQLITE_CONSTRAINT_UNIQUE:
            raise EmailTaken() from error
        raise


def user_from_row(row: UserRow) -> User:
    user_id, email, role, created_at = row
    return User(
        id=UserId(user_id),
        email=EmailAddress(email),
        role=Role(role),
        created_at=parse_timestamp(created_at),
    )


def format_timestamp(value: datetime) -> str:
    return value.astimezone(UTC).strftime(TIMESTAMP_FORMAT)


def parse_timestamp(text: str) -> datetime:
    return datetime.strptime(text, TIMESTAMP_FORMAT).replace(tzinfo=UTC)
