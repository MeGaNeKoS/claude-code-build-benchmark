import sqlite3
from collections.abc import Iterator
from contextlib import contextmanager
from pathlib import Path

BEGIN_WRITE_SQL = "BEGIN IMMEDIATE"
ROLLBACK_SQL = "ROLLBACK"


@contextmanager
def hold_write_lock(database_path: Path) -> Iterator[None]:
    connection = sqlite3.connect(database_path, isolation_level=None)
    try:
        connection.execute(BEGIN_WRITE_SQL)
        yield
    finally:
        if connection.in_transaction:
            connection.execute(ROLLBACK_SQL)
        connection.close()
