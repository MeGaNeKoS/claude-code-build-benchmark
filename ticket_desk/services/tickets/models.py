from dataclasses import dataclass
from enum import StrEnum


class TicketStatus(StrEnum):
    OPEN = "open"
    IN_PROGRESS = "in_progress"
    RESOLVED = "resolved"
    CLOSED = "closed"


@dataclass(frozen=True)
class Ticket:
    id: str
    owner_id: str
    assignee_id: str | None
    title: str
    description: str
    status: TicketStatus
    created_at: int
    updated_at: int
    resolved_at: int | None
    closed_at: int | None


@dataclass(frozen=True)
class Comment:
    id: str
    ticket_id: str
    author_id: str
    body: str
    created_at: int


@dataclass(frozen=True)
class TicketPage:
    items: list[Ticket]
    has_more: bool


@dataclass(frozen=True)
class CommentPage:
    items: list[Comment]
    has_more: bool
