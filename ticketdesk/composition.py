from pathlib import Path

from fastapi import FastAPI

from ticketdesk.infrastructure.config.settings import Config
from ticketdesk.infrastructure.database.database import (
    ENVIRONMENT_VARIABLE_NAME,
    open_database,
)
from ticketdesk.infrastructure.database.errors import DatabaseOpenError, MigrationError
from ticketdesk.infrastructure.database.migrations import apply_migrations
from ticketdesk.infrastructure.passwords.scrypt import ScryptPasswordHasher
from ticketdesk.pkg.clock.clock import Clock
from ticketdesk.repositories.accounts.sessions import SqliteSessionStore
from ticketdesk.repositories.accounts.users import SqliteUserStore
from ticketdesk.repositories.tickets.tickets import SqliteTicketRepository
from ticketdesk.server.rest.app import create_rest_app
from ticketdesk.services.accounts.accounts import (
    EmailAddress,
    Password,
    new_session_token,
    parse_email,
    parse_password,
)
from ticketdesk.services.accounts.errors import (
    AccountsStorageUnavailable,
    AgentEmailHeldByCustomer,
    InvalidEmail,
    InvalidPassword,
)
from ticketdesk.services.accounts.service import AccountService
from ticketdesk.services.accounts.sign_in_limit import SignInFailures
from ticketdesk.services.tickets.service import TicketService

MIGRATIONS_DIR = Path(__file__).resolve().parent.parent / "migrations"
AGENT_EMAIL_SETTING = "TICKETDESK_AGENT_EMAIL"
AGENT_PASSWORD_SETTING = "TICKETDESK_AGENT_PASSWORD"


class StartupError(Exception):
    pass


def seed_agent(accounts: AccountService, config: Config) -> None:
    email = parse_agent_email(config.agent_email)
    password = parse_agent_password(config.agent_password)
    try:
        accounts.ensure_agent(email, password)
    except AgentEmailHeldByCustomer as error:
        raise StartupError(
            f"{AGENT_EMAIL_SETTING} is held by a customer account"
        ) from error
    except AccountsStorageUnavailable as error:
        raise StartupError(
            "database is unavailable while seeding the agent account; "
            f"check {ENVIRONMENT_VARIABLE_NAME}"
        ) from error


def parse_agent_email(raw: str) -> EmailAddress:
    try:
        return parse_email(raw)
    except InvalidEmail as error:
        raise StartupError(
            f"{AGENT_EMAIL_SETTING} is invalid: {error.detail}"
        ) from error


def parse_agent_password(raw: str) -> Password:
    try:
        return parse_password(raw)
    except InvalidPassword as error:
        raise StartupError(
            f"{AGENT_PASSWORD_SETTING} is invalid: {error.detail}"
        ) from error


def build_app(config: Config, clock: Clock) -> FastAPI:
    try:
        database = open_database(config.database_path)
        apply_migrations(database, MIGRATIONS_DIR)
    except (DatabaseOpenError, MigrationError) as error:
        raise StartupError(str(error)) from error
    accounts = AccountService(
        users=SqliteUserStore(database),
        sessions=SqliteSessionStore(database),
        hasher=ScryptPasswordHasher(),
        failures=SignInFailures(),
        new_token=new_session_token,
        clock=clock,
    )
    seed_agent(accounts, config)
    tickets = TicketService(
        tickets=SqliteTicketRepository(database),
        clock=clock,
    )
    return create_rest_app(accounts, tickets)
