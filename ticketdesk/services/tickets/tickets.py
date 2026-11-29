from dataclasses import dataclass
from datetime import datetime
from enum import StrEnum
from typing import NewType

from ticketdesk.services.tickets.errors import (
    BODY_FIELD,
    DESCRIPTION_FIELD,
    EMPTY_TEXT_CODE_SUFFIX,
    TITLE_FIELD,
    TOO_LONG_TEXT_CODE_SUFFIX,
    InvalidTicketField,
)

MAX_TITLE_LENGTH = 200
MAX_DESCRIPTION_LENGTH = 10000
MAX_COMMENT_LENGTH = 5000

TicketId = NewType("TicketId", int)
ParticipantId = NewType("ParticipantId", int)
CommentId = NewType("CommentId", int)


class TicketStatus(StrEnum):
    OPEN = "open"
    IN_PROGRESS = "in_progress"
    RESOLVED = "resolved"
    CLOSED = "closed"


@dataclass(frozen=True)
class TicketTitle:
    value: str


@dataclass(frozen=True)
class TicketDescription:
    value: str


@dataclass(frozen=True)
class NewTicket:
    owner_id: ParticipantId
    title: TicketTitle
    description: TicketDescription
    created_at: datetime


@dataclass(frozen=True)
class Ticket:
    id: TicketId
    owner_id: ParticipantId
    assignee_id: ParticipantId | None
    title: TicketTitle
    description: TicketDescription
    status: TicketStatus
    created_at: datetime
    updated_at: datetime
    resolved_at: datetime | None
    closed_at: datetime | None


@dataclass(frozen=True)
class PageRequest:
    limit: int
    cursor: TicketId | None


@dataclass(frozen=True)
class TicketPage:
    tickets: list[Ticket]
    next_cursor: TicketId | None


@dataclass(frozen=True)
class CommentBody:
    value: str


@dataclass(frozen=True)
class NewComment:
    ticket_id: TicketId
    author_id: ParticipantId
    body: CommentBody
    created_at: datetime


@dataclass(frozen=True)
class Comment:
    id: CommentId
    ticket_id: TicketId
    author_id: ParticipantId
    body: CommentBody
    created_at: datetime


@dataclass(frozen=True)
class CommentPageRequest:
    limit: int
    cursor: CommentId | None


@dataclass(frozen=True)
class CommentPage:
    comments: list[Comment]
    next_cursor: CommentId | None


def parse_title(raw: str) -> TicketTitle:
    return TicketTitle(checked_text(raw, TITLE_FIELD, MAX_TITLE_LENGTH))


def parse_description(raw: str) -> TicketDescription:
    return TicketDescription(
        checked_text(raw, DESCRIPTION_FIELD, MAX_DESCRIPTION_LENGTH)
    )


def parse_comment_body(raw: str) -> CommentBody:
    return CommentBody(checked_text(raw, BODY_FIELD, MAX_COMMENT_LENGTH))


def checked_text(raw: str, field: str, max_length: int) -> str:
    trimmed = raw.strip()
    if not trimmed:
        raise InvalidTicketField(
            field, field + EMPTY_TEXT_CODE_SUFFIX, f"{field} must not be empty"
        )
    if len(trimmed) > max_length:
        raise InvalidTicketField(
            field,
            field + TOO_LONG_TEXT_CODE_SUFFIX,
            f"{field} must be at most {max_length} characters",
        )
    return trimmed
