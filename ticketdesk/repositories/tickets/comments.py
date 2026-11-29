import sqlite3

from ticketdesk.infrastructure.database.timestamps import (
    format_timestamp,
    parse_timestamp,
)
from ticketdesk.services.tickets.tickets import (
    Comment,
    CommentBody,
    CommentId,
    CommentPage,
    CommentPageRequest,
    NewComment,
    ParticipantId,
    TicketId,
)

COMMENT_COLUMNS = "id, ticket_id, author_id, body, created_at"
INSERT_COMMENT_SQL = (
    "INSERT INTO comments (ticket_id, author_id, body, created_at) "
    "VALUES (?, ?, ?, ?) "
    f"RETURNING {COMMENT_COLUMNS}"
)
SELECT_COMMENT_PAGE_SQL = (
    f"SELECT {COMMENT_COLUMNS} FROM comments "
    "WHERE ticket_id = ? AND (? IS NULL OR id > ?) "
    "ORDER BY id ASC LIMIT ?"
)
EXTRA_ROW_FOR_NEXT_CURSOR = 1

CommentRow = tuple[int, int, int, str, str]


def insert_comment(connection: sqlite3.Connection, new_comment: NewComment) -> Comment:
    row: CommentRow = connection.execute(
        INSERT_COMMENT_SQL,
        (
            new_comment.ticket_id,
            new_comment.author_id,
            new_comment.body.value,
            format_timestamp(new_comment.created_at),
        ),
    ).fetchone()
    return comment_from_row(row)


def select_comment_page(
    connection: sqlite3.Connection, ticket_id: TicketId, page: CommentPageRequest
) -> CommentPage:
    rows: list[CommentRow] = connection.execute(
        SELECT_COMMENT_PAGE_SQL,
        (
            ticket_id,
            page.cursor,
            page.cursor,
            page.limit + EXTRA_ROW_FOR_NEXT_CURSOR,
        ),
    ).fetchall()
    comments = [comment_from_row(row) for row in rows[: page.limit]]
    has_more = len(rows) > page.limit
    return CommentPage(
        comments=comments,
        next_cursor=comments[-1].id if has_more else None,
    )


def comment_from_row(row: CommentRow) -> Comment:
    comment_id, ticket_id, author_id, body, created_at = row
    return Comment(
        id=CommentId(comment_id),
        ticket_id=TicketId(ticket_id),
        author_id=ParticipantId(author_id),
        body=CommentBody(body),
        created_at=parse_timestamp(created_at),
    )
