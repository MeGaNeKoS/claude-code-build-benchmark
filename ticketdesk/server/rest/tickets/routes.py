from collections.abc import Callable
from datetime import datetime
from typing import Annotated

from fastapi import APIRouter, Depends
from pydantic import BaseModel, StrictStr

from ticketdesk.server.rest.pagination import (
    DEFAULT_PAGE_SIZE,
    PageCursor,
    PageLimit,
    comment_page_request,
    page_request,
)
from ticketdesk.services.accounts.accounts import Actor
from ticketdesk.services.tickets.service import TicketService
from ticketdesk.services.tickets.tickets import (
    Comment,
    CommentPage,
    Ticket,
    TicketId,
    TicketPage,
    parse_comment_body,
    parse_description,
    parse_title,
)

CREATED_STATUS = 201


class OpenTicketRequest(BaseModel):
    title: StrictStr
    description: StrictStr


class AddCommentRequest(BaseModel):
    body: StrictStr


class CommentResponse(BaseModel):
    id: int
    ticket_id: int
    author_id: int
    body: str
    created_at: datetime


class CommentListResponse(BaseModel):
    comments: list[CommentResponse]
    next_cursor: int | None


class TicketResponse(BaseModel):
    id: int
    owner_id: int
    assignee_id: int | None
    title: str
    description: str
    status: str
    created_at: datetime
    updated_at: datetime
    resolved_at: datetime | None
    closed_at: datetime | None


class TicketListResponse(BaseModel):
    tickets: list[TicketResponse]
    next_cursor: int | None


def ticket_response(ticket: Ticket) -> TicketResponse:
    return TicketResponse(
        id=ticket.id,
        owner_id=ticket.owner_id,
        assignee_id=ticket.assignee_id,
        title=ticket.title.value,
        description=ticket.description.value,
        status=ticket.status.value,
        created_at=ticket.created_at,
        updated_at=ticket.updated_at,
        resolved_at=ticket.resolved_at,
        closed_at=ticket.closed_at,
    )


def ticket_list_response(page: TicketPage) -> TicketListResponse:
    return TicketListResponse(
        tickets=[ticket_response(ticket) for ticket in page.tickets],
        next_cursor=page.next_cursor,
    )


def comment_response(comment: Comment) -> CommentResponse:
    return CommentResponse(
        id=comment.id,
        ticket_id=comment.ticket_id,
        author_id=comment.author_id,
        body=comment.body.value,
        created_at=comment.created_at,
    )


def comment_list_response(page: CommentPage) -> CommentListResponse:
    return CommentListResponse(
        comments=[comment_response(comment) for comment in page.comments],
        next_cursor=page.next_cursor,
    )


def tickets_router(
    tickets: TicketService, current_actor: Callable[..., Actor]
) -> APIRouter:
    router = APIRouter()
    CurrentActor = Annotated[Actor, Depends(current_actor)]

    @router.post("/tickets", status_code=CREATED_STATUS, response_model=TicketResponse)
    def open_ticket(body: OpenTicketRequest, actor: CurrentActor) -> TicketResponse:
        title = parse_title(body.title)
        description = parse_description(body.description)
        return ticket_response(tickets.open_ticket(actor, title, description))

    @router.get("/tickets", response_model=TicketListResponse)
    def list_tickets(
        actor: CurrentActor,
        limit: PageLimit = DEFAULT_PAGE_SIZE,
        cursor: PageCursor = None,
    ) -> TicketListResponse:
        page = tickets.list_tickets(actor, page_request(limit, cursor))
        return ticket_list_response(page)

    @router.get("/tickets/{ticket_id}", response_model=TicketResponse)
    def get_ticket(ticket_id: int, actor: CurrentActor) -> TicketResponse:
        return ticket_response(tickets.get_ticket(actor, TicketId(ticket_id)))

    @router.post("/tickets/{ticket_id}/take", response_model=TicketResponse)
    def take_ticket(ticket_id: int, actor: CurrentActor) -> TicketResponse:
        return ticket_response(tickets.take_ticket(actor, TicketId(ticket_id)))

    @router.post("/tickets/{ticket_id}/resolve", response_model=TicketResponse)
    def resolve_ticket(ticket_id: int, actor: CurrentActor) -> TicketResponse:
        return ticket_response(tickets.resolve_ticket(actor, TicketId(ticket_id)))

    @router.post("/tickets/{ticket_id}/reopen", response_model=TicketResponse)
    def reopen_ticket(ticket_id: int, actor: CurrentActor) -> TicketResponse:
        return ticket_response(tickets.reopen_ticket(actor, TicketId(ticket_id)))

    @router.post(
        "/tickets/{ticket_id}/comments",
        status_code=CREATED_STATUS,
        response_model=CommentResponse,
    )
    def add_comment(
        ticket_id: int, body: AddCommentRequest, actor: CurrentActor
    ) -> CommentResponse:
        comment_body = parse_comment_body(body.body)
        comment = tickets.add_comment(actor, TicketId(ticket_id), comment_body)
        return comment_response(comment)

    @router.get("/tickets/{ticket_id}/comments", response_model=CommentListResponse)
    def list_comments(
        ticket_id: int,
        actor: CurrentActor,
        limit: PageLimit = DEFAULT_PAGE_SIZE,
        cursor: PageCursor = None,
    ) -> CommentListResponse:
        page = tickets.list_comments(
            actor, TicketId(ticket_id), comment_page_request(limit, cursor)
        )
        return comment_list_response(page)

    return router
