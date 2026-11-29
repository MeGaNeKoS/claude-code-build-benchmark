from dataclasses import dataclass, field
from datetime import datetime
from enum import StrEnum
from typing import NewType

from email_validator import EmailNotValidError, validate_email

from ticketdesk.services.accounts.errors import (
    PASSWORD_TOO_LONG,
    PASSWORD_TOO_SHORT,
    InvalidEmail,
    InvalidPassword,
)

MIN_PASSWORD_LENGTH = 12
MAX_PASSWORD_LENGTH = 128

UserId = NewType("UserId", int)
PasswordHash = NewType("PasswordHash", str)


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


def parse_email(raw: str) -> EmailAddress:
    try:
        checked = validate_email(raw, check_deliverability=False)
    except EmailNotValidError as error:
        raise InvalidEmail(str(error)) from error
    return EmailAddress(checked.normalized.lower())


def parse_password(raw: str) -> Password:
    if len(raw) < MIN_PASSWORD_LENGTH:
        raise InvalidPassword(PASSWORD_TOO_SHORT, f"password must be at least {MIN_PASSWORD_LENGTH} characters")
    if len(raw) > MAX_PASSWORD_LENGTH:
        raise InvalidPassword(PASSWORD_TOO_LONG, f"password must be at most {MAX_PASSWORD_LENGTH} characters")
    return Password(raw)
