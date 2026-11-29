import sqlite3
from collections.abc import Callable, Iterator
from contextlib import contextmanager
from datetime import UTC, datetime
from typing import TypeVar

from ticketdesk.infrastructure.database.database import Database, is_storage_unavailable
from ticketdesk.services.accounts.accounts import (
    EmailAddress,
    NewUser,
    PasswordHash,
    Role,
    StoredCredentials,
    User,
    UserId,
)
from ticketdesk.services.accounts.errors import AccountsStorageUnavailable, EmailTaken

TIMESTAMP_FORMAT = "%Y-%m-%dT%H:%M:%SZ"
BEGIN_WRITE_SQL = "BEGIN IMMEDIATE"
COMMIT_SQL = "COMMIT"
ROLLBACK_SQL = "ROLLBACK"
INSERT_USER_SQL = (
    "INSERT INTO users (email, password_hash, role, created_at) VALUES (?, ?, ?, ?)"
)
SELECT_USER_BY_EMAIL_SQL = (
    "SELECT id, email, role, created_at FROM users WHERE email = ?"
)
SELECT_CREDENTIALS_BY_EMAIL_SQL = "SELECT id, password_hash FROM users WHERE email = ?"
UPDATE_PASSWORD_HASH_SQL = "UPDATE users SET password_hash = ? WHERE id = ?"

UserRow = tuple[int, str, str, str]
CredentialsRow = tuple[int, str]
ResultT = TypeVar("ResultT")


class SqliteUserStore:
    def __init__(self, database: Database) -> None:
        self._database = database

    def add_user(self, new_user: NewUser) -> User:
        with (
            storage_errors_as_accounts_errors(),
            self._database.connect() as connection,
        ):
            return insert_user(connection, new_user)

    def find_credentials(self, email: EmailAddress) -> StoredCredentials | None:
        with (
            storage_errors_as_accounts_errors(),
            self._database.connect() as connection,
        ):
            row: CredentialsRow | None = connection.execute(
                SELECT_CREDENTIALS_BY_EMAIL_SQL, (email.value,)
            ).fetchone()
        return None if row is None else credentials_from_row(row)

    def find_user(self, email: EmailAddress) -> User | None:
        with (
            storage_errors_as_accounts_errors(),
            self._database.connect() as connection,
        ):
            row: UserRow | None = connection.execute(
                SELECT_USER_BY_EMAIL_SQL, (email.value,)
            ).fetchone()
        return None if row is None else user_from_row(row)

    def set_password_hash(self, user_id: UserId, password_hash: PasswordHash) -> None:
        with (
            storage_errors_as_accounts_errors(),
            self._database.connect() as connection,
        ):
            connection.execute(UPDATE_PASSWORD_HASH_SQL, (password_hash, user_id))


@contextmanager
def storage_errors_as_accounts_errors() -> Iterator[None]:
    try:
        yield
    except sqlite3.Error as error:
        if is_storage_unavailable(error):
            raise AccountsStorageUnavailable() from error
        raise


def in_write_transaction(
    connection: sqlite3.Connection, write: Callable[[], ResultT]
) -> ResultT:
    connection.execute(BEGIN_WRITE_SQL)
    try:
        result = write()
    except Exception:
        connection.execute(ROLLBACK_SQL)
        raise
    connection.execute(COMMIT_SQL)
    return result


def insert_user(connection: sqlite3.Connection, new_user: NewUser) -> User:
    row = in_write_transaction(
        connection, lambda: write_user_and_fetch(connection, new_user)
    )
    return user_from_row(row)


def write_user_and_fetch(connection: sqlite3.Connection, new_user: NewUser) -> UserRow:
    write_user_row(connection, new_user)
    row: UserRow = connection.execute(
        SELECT_USER_BY_EMAIL_SQL, (new_user.email.value,)
    ).fetchone()
    return row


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


def credentials_from_row(row: CredentialsRow) -> StoredCredentials:
    user_id, password_hash = row
    return StoredCredentials(
        user_id=UserId(user_id), password_hash=PasswordHash(password_hash)
    )


def format_timestamp(value: datetime) -> str:
    return value.astimezone(UTC).strftime(TIMESTAMP_FORMAT)


def parse_timestamp(text: str) -> datetime:
    return datetime.strptime(text, TIMESTAMP_FORMAT).replace(tzinfo=UTC)
