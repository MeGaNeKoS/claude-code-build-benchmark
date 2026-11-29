import sqlite3
from collections.abc import Iterator
from contextlib import contextmanager
from pathlib import Path

from ticketdesk.infrastructure.database.errors import DatabaseOpenError

SQLITE_BUSY_TIMEOUT_SECONDS = 5.0
ENVIRONMENT_VARIABLE_NAME = "TICKETDESK_DATABASE_PATH"
SQLITE_PRIMARY_CODE_MASK = 0xFF
STORAGE_UNAVAILABLE_CODES = frozenset(
    {sqlite3.SQLITE_BUSY, sqlite3.SQLITE_LOCKED, sqlite3.SQLITE_IOERR}
)
BEGIN_WRITE_SQL = "BEGIN IMMEDIATE"
COMMIT_SQL = "COMMIT"
ROLLBACK_SQL = "ROLLBACK"


class Database:
    def __init__(self, path: Path) -> None:
        self._path = path

    @contextmanager
    def connect(self) -> Iterator[sqlite3.Connection]:
        connection = sqlite3.connect(
            self._path, timeout=SQLITE_BUSY_TIMEOUT_SECONDS, isolation_level=None
        )
        try:
            connection.execute("PRAGMA foreign_keys = ON")
            yield connection
        finally:
            connection.close()


@contextmanager
def write_transaction(database: Database) -> Iterator[sqlite3.Connection]:
    with database.connect() as connection:
        connection.execute(BEGIN_WRITE_SQL)
        try:
            yield connection
        except BaseException:
            connection.execute(ROLLBACK_SQL)
            raise
        connection.execute(COMMIT_SQL)


def is_storage_unavailable(error: sqlite3.Error) -> bool:
    primary_code = (error.sqlite_errorcode or 0) & SQLITE_PRIMARY_CODE_MASK
    return primary_code in STORAGE_UNAVAILABLE_CODES


def open_database(path: Path) -> Database:
    if not path.parent.is_dir():
        raise DatabaseOpenError(
            f"{ENVIRONMENT_VARIABLE_NAME}: parent folder {path.parent} does not exist"
        )
    database = Database(path)
    try:
        with database.connect() as connection:
            connection.execute("PRAGMA journal_mode = WAL").fetchone()
    except sqlite3.Error as error:
        raise DatabaseOpenError(
            f"{ENVIRONMENT_VARIABLE_NAME}: cannot open database file {path}: {error}"
        ) from error
    return database
