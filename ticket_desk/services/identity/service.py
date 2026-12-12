from collections.abc import Callable
from typing import Protocol

from email_validator import EmailNotValidError, validate_email

from ticket_desk.infrastructure.credentials.argon2_credentials import Argon2Credentials
from ticket_desk.services.identity.errors import InvalidCredentials, InvalidInput, SessionInvalid
from ticket_desk.services.identity.models import AccountCredentials, Actor, AgentAccount


class IdentityStore(Protocol):
    def provision_agent(self, email: str, password_hash: str, account_id: str, now: int) -> AgentAccount: ...
    def agent_password_hash(self) -> str | None: ...
    def account_by_email(self, email: str) -> AccountCredentials | None: ...
    def create_customer(self, account_id: str, email: str, password_hash: str, now: int) -> None: ...
    def create_session(self, token_digest: str, account_id: str, expires_at: int) -> None: ...
    def actor_for_token(self, token_digest: str, now: int) -> Actor | None: ...
    def delete_expired_sessions(self, expired_at_or_before: int, count: int) -> int: ...


class IdentityService:
    def __init__(self, repository: IdentityStore, credentials: Argon2Credentials, clock: Callable[[], int]):
        self.repository = repository
        self.credentials = credentials
        self.clock = clock
        self.dummy_hash = credentials.hash("ticket-desk-dummy-password-value")

    def provision_agent(self, email: str, password: str) -> AgentAccount:
        email = self.canonical_email(email)
        existing_hash = self.repository.agent_password_hash()
        password_hash = self.credentials.hash(password)
        if existing_hash is not None and self.credentials.verify(existing_hash, password):
            password_hash = existing_hash
        return self.repository.provision_agent(email, password_hash, self.credentials.new_id(), self.clock())

    def canonical_email(self, email: str) -> str:
        try:
            canonical = validate_email(email, check_deliverability=False).normalized
        except EmailNotValidError as error:
            raise InvalidInput() from error
        if len(canonical.encode("utf-8")) > 254:
            raise InvalidInput()
        return canonical.casefold()

    def valid_password(self, password: str) -> bool:
        return 15 <= len(password) <= 128 and len(password.encode("utf-8")) <= 512

    def signup(self, email: str, password: str) -> None:
        canonical = self.canonical_email(email)
        if not self.valid_password(password):
            raise InvalidInput()
        self.repository.create_customer(self.credentials.new_id(), canonical, self.credentials.hash(password), self.clock())

    def signin(self, email: str, password: str) -> dict[str, str | int]:
        canonical = self.canonical_email(email)
        row = self.repository.account_by_email(canonical)
        password_hash = row.password_hash if row is not None else self.dummy_hash
        matched = self.credentials.verify(password_hash, password)
        if row is None or not matched:
            raise InvalidCredentials()
        token = self.credentials.new_token()
        expires_at = self.clock() + 86400000
        self.repository.create_session(self.credentials.digest(token), row.id, expires_at)
        return {"access_token": token, "token_type": "Bearer", "expires_at": expires_at}

    def authenticate(self, token: str):
        actor = self.repository.actor_for_token(self.credentials.digest(token), self.clock())
        if actor is None:
            raise SessionInvalid()
        return actor

    def cleanup_expired_sessions(self, count: int = 100) -> int:
        return self.repository.delete_expired_sessions(self.clock(), count)
