from pathlib import Path

from fastapi import FastAPI

from ticketdesk.infrastructure.config.settings import Config
from ticketdesk.infrastructure.database.database import open_database
from ticketdesk.infrastructure.database.errors import DatabaseOpenError, MigrationError
from ticketdesk.infrastructure.database.migrations import apply_migrations
from ticketdesk.infrastructure.passwords.scrypt import ScryptPasswordHasher
from ticketdesk.pkg.clock.clock import Clock
from ticketdesk.repositories.accounts.users import SqliteUserStore
from ticketdesk.server.rest.app import create_rest_app
from ticketdesk.services.accounts.service import AccountService

MIGRATIONS_DIR = Path(__file__).resolve().parent.parent / "migrations"


class StartupError(Exception):
    pass


def build_app(config: Config, clock: Clock) -> FastAPI:
    try:
        database = open_database(config.database_path)
        apply_migrations(database, MIGRATIONS_DIR)
    except (DatabaseOpenError, MigrationError) as error:
        raise StartupError(str(error)) from error
    accounts = AccountService(SqliteUserStore(database), ScryptPasswordHasher(), clock)
    return create_rest_app(accounts)
