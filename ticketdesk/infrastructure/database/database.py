import sqlite3
from collections.abc import Iterator
from contextlib import contextmanager
from pathlib import Path

from ticketdesk.infrastructure.database.errors import DatabaseOpenError

SQLITE_BUSY_TIMEOUT_SECONDS = 5.0
ENVIRONMENT_VARIABLE_NAME = "TICKETDESK_DATABASE_PATH"


class Database:
    def __init__(self, path: Path) -> None:
        self._path = path

    @contextmanager
    def connect(self) -> Iterator[sqlite3.Connection]:
        connection = sqlite3.connect(self._path, timeout=SQLITE_BUSY_TIMEOUT_SECONDS, isolation_level=None)
        try:
            connection.execute("PRAGMA foreign_keys = ON")
            yield connection
        finally:
            connection.close()


def open_database(path: Path) -> Database:
    if not path.parent.is_dir():
        raise DatabaseOpenError(f"{ENVIRONMENT_VARIABLE_NAME}: parent folder {path.parent} does not exist")
    database = Database(path)
    try:
        with database.connect() as connection:
            connection.execute("PRAGMA journal_mode = WAL").fetchone()
    except sqlite3.Error as error:
        raise DatabaseOpenError(f"{ENVIRONMENT_VARIABLE_NAME}: cannot open database file {path}: {error}") from error
    return database
