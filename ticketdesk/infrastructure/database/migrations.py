import re
import sqlite3
from dataclasses import dataclass
from pathlib import Path

from ticketdesk.infrastructure.database.database import Database
from ticketdesk.infrastructure.database.errors import MigrationError

MIGRATION_FILE_PATTERN = re.compile(r"(\d{4})_.+\.up\.sql")


@dataclass(frozen=True)
class Migration:
    number: int
    path: Path


def apply_migrations(database: Database, migrations_dir: Path) -> None:
    if not migrations_dir.is_dir():
        raise MigrationError(f"migrations folder {migrations_dir} does not exist")
    migrations = discover_migrations(migrations_dir)
    applied_version = read_user_version(database)
    for migration in migrations:
        if migration.number > applied_version:
            apply_migration(database, migration)


def discover_migrations(migrations_dir: Path) -> list[Migration]:
    migrations = [parse_migration_file(path) for path in migrations_dir.iterdir()]
    return sorted((migration for migration in migrations if migration is not None), key=lambda m: m.number)


def parse_migration_file(path: Path) -> Migration | None:
    match = MIGRATION_FILE_PATTERN.fullmatch(path.name)
    if match is None:
        return None
    return Migration(number=int(match.group(1)), path=path)


def read_user_version(database: Database) -> int:
    with database.connect() as connection:
        row = connection.execute("PRAGMA user_version").fetchone()
    return int(row[0])


def apply_migration(database: Database, migration: Migration) -> None:
    sql = migration.path.read_text(encoding="utf-8")
    script = f"BEGIN IMMEDIATE;\n{sql}\nPRAGMA user_version = {migration.number};\nCOMMIT;"
    with database.connect() as connection:
        try:
            connection.executescript(script)
        except sqlite3.Error as error:
            if connection.in_transaction:
                connection.execute("ROLLBACK")
            raise MigrationError(f"migration {migration.path.name} failed and was rolled back: {error}") from error
