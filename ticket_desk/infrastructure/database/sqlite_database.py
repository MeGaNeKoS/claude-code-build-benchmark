from contextlib import contextmanager
import sqlite3
from pathlib import Path
from typing import Iterator


class DatabaseUnavailable(Exception):
    pass


class DatabaseFailure(Exception):
    pass


class SQLiteDatabase:
    def __init__(self, path: str):
        self.path = path

    def connect(self) -> sqlite3.Connection:
        try:
            connection = sqlite3.connect(self.path, timeout=1.0, isolation_level=None)
            connection.row_factory = sqlite3.Row
            connection.execute("PRAGMA foreign_keys = ON")
            connection.execute("PRAGMA journal_mode = DELETE")
            connection.execute("PRAGMA synchronous = FULL")
            connection.execute("PRAGMA busy_timeout = 1000")
            return connection
        except sqlite3.OperationalError as error:
            raise DatabaseUnavailable() from error
        except sqlite3.DatabaseError as error:
            raise DatabaseFailure() from error

    def migrate(self, migrations: Path) -> None:
        connection = self.connect()
        try:
            version = connection.execute("PRAGMA user_version").fetchone()[0]
            for path in sorted(migrations.glob("[0-9][0-9][0-9]_*.sql")):
                migration_version = int(path.name[:3])
                if migration_version > version:
                    connection.executescript(path.read_text(encoding="utf-8"))
        except sqlite3.OperationalError as error:
            raise DatabaseUnavailable() from error
        except sqlite3.DatabaseError as error:
            raise DatabaseFailure() from error
        finally:
            connection.close()

    @contextmanager
    def write(self) -> Iterator[sqlite3.Connection]:
        connection = self.connect()
        try:
            connection.execute("BEGIN IMMEDIATE")
            yield connection
            connection.commit()
        except sqlite3.OperationalError as error:
            connection.rollback()
            raise DatabaseUnavailable() from error
        except sqlite3.DatabaseError as error:
            connection.rollback()
            raise DatabaseFailure() from error
        finally:
            connection.close()

    def ready(self) -> bool:
        connection = self.connect()
        try:
            return connection.execute("PRAGMA user_version").fetchone()[0] == 1 and connection.execute("SELECT 1 FROM sqlite_master WHERE type='table' AND name='accounts'").fetchone() is not None
        except sqlite3.OperationalError as error:
            raise DatabaseUnavailable() from error
        except sqlite3.DatabaseError as error:
            raise DatabaseFailure() from error
        finally:
            connection.close()
