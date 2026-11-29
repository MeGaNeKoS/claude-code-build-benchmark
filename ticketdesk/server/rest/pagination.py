from typing import Annotated

from fastapi import Query

from ticketdesk.services.tickets.tickets import (
    CommentId,
    CommentPageRequest,
    PageRequest,
    TicketId,
)

DEFAULT_PAGE_SIZE = 50
MAX_PAGE_SIZE = 100
MIN_PAGE_SIZE = 1
MIN_CURSOR_ID = 1

PageLimit = Annotated[int, Query(ge=MIN_PAGE_SIZE, le=MAX_PAGE_SIZE)]
PageCursor = Annotated[int | None, Query(ge=MIN_CURSOR_ID)]


def page_request(limit: int, cursor: int | None) -> PageRequest:
    return PageRequest(
        limit=limit,
        cursor=None if cursor is None else TicketId(cursor),
    )


def comment_page_request(limit: int, cursor: int | None) -> CommentPageRequest:
    return CommentPageRequest(
        limit=limit,
        cursor=None if cursor is None else CommentId(cursor),
    )
