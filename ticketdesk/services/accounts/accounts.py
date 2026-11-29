import hashlib
import secrets
from dataclasses import dataclass, field
from datetime import datetime, timedelta
from enum import StrEnum
from typing import NewType

from email_validator import EmailNotValidError, validate_email

from ticketdesk.services.accounts.errors import (
    PASSWORD_TOO_LONG,
    PASSWORD_TOO_SHORT,
    AgentEmailHeldByCustomer,
    InvalidEmail,
    InvalidPassword,
)

MIN_PASSWORD_LENGTH = 12
MAX_PASSWORD_LENGTH = 128
SESSION_LIFETIME = timedelta(hours=24)
TOKEN_BYTES = 32
TOKEN_ENCODING = "utf-8"

UserId = NewType("UserId", int)
PasswordHash = NewType("PasswordHash", str)
SessionToken = NewType("SessionToken", str)
TokenDigest = NewType("TokenDigest", str)


class Role(StrEnum):
    CUSTOMER = "customer"
    AGENT = "agent"


@dataclass(frozen=True)
class EmailAddress:
    value: str


@dataclass(frozen=True, repr=False)
class Password:
    value: str


@dataclass(frozen=True)
class NewUser:
    email: EmailAddress
    password_hash: PasswordHash = field(repr=False)
    role: Role
    created_at: datetime


@dataclass(frozen=True)
class User:
    id: UserId
    email: EmailAddress
    role: Role
    created_at: datetime


@dataclass(frozen=True)
class StoredCredentials:
    user_id: UserId
    password_hash: PasswordHash = field(repr=False)


@dataclass(frozen=True)
class NewSession:
    token_digest: TokenDigest
    user_id: UserId
    created_at: datetime
    expires_at: datetime


@dataclass(frozen=True)
class IssuedSession:
    token: SessionToken = field(repr=False)
    expires_at: datetime


@dataclass(frozen=True)
class SessionRecord:
    user_id: UserId
    role: Role
    expires_at: datetime


@dataclass(frozen=True)
class Actor:
    user_id: UserId
    role: Role


def session_is_active(expires_at: datetime, now: datetime) -> bool:
    return now < expires_at


def parse_email(raw: str) -> EmailAddress:
    try:
        checked = validate_email(raw, check_deliverability=False)
    except EmailNotValidError as error:
        raise InvalidEmail(str(error)) from error
    return EmailAddress(checked.normalized.lower())


def parse_password(raw: str) -> Password:
    if len(raw) < MIN_PASSWORD_LENGTH:
        raise InvalidPassword(
            PASSWORD_TOO_SHORT,
            f"password must be at least {MIN_PASSWORD_LENGTH} characters",
        )
    if len(raw) > MAX_PASSWORD_LENGTH:
        raise InvalidPassword(
            PASSWORD_TOO_LONG,
            f"password must be at most {MAX_PASSWORD_LENGTH} characters",
        )
    return Password(raw)


def sign_in_attempt_key(email_text: str) -> str:
    return email_text.strip().lower()


def new_session_token() -> SessionToken:
    return SessionToken(secrets.token_urlsafe(TOKEN_BYTES))


def token_digest(token: SessionToken) -> TokenDigest:
    return TokenDigest(hashlib.sha256(token.encode(TOKEN_ENCODING)).hexdigest())


def session_expiry(issued_at: datetime) -> datetime:
    return issued_at + SESSION_LIFETIME


def new_session(user_id: UserId, token: SessionToken, now: datetime) -> NewSession:
    return NewSession(
        token_digest=token_digest(token),
        user_id=user_id,
        created_at=now,
        expires_at=session_expiry(now),
    )


@dataclass(frozen=True)
class CreateAgent:
    pass


@dataclass(frozen=True)
class ResetAgentPassword:
    user_id: UserId


AgentSeedingAction = CreateAgent | ResetAgentPassword


def agent_seeding_action(existing: User | None) -> AgentSeedingAction:
    if existing is None:
        return CreateAgent()
    match existing.role:
        case Role.AGENT:
            return ResetAgentPassword(existing.id)
        case Role.CUSTOMER:
            raise AgentEmailHeldByCustomer()
