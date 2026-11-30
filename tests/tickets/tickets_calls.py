from collections.abc import Callable, Mapping
from datetime import datetime

from tests.support.client import Call, Client, Reply

TICKETS_PATH = "/tickets"
TICKET_ID_FIELD = "id"
UTC_TEXT_FORMAT = "%Y-%m-%dT%H:%M:%SZ"


def open_ticket(client: Client, token: str, body: object) -> Reply:
    return client.send(Call("POST", TICKETS_PATH, token=token, body=body))


def get_ticket(client: Client, token: str, ticket_id: int) -> Reply:
    return client.send(Call("GET", f"{TICKETS_PATH}/{ticket_id}", token=token))


def list_tickets(
    client: Client, token: str, query: Mapping[str, str] | None = None
) -> Reply:
    return client.send(Call("GET", TICKETS_PATH, token=token, query=query or {}))


def take_ticket(client: Client, token: str, ticket_id: int) -> Reply:
    return client.send(Call("POST", f"{TICKETS_PATH}/{ticket_id}/take", token=token))


def resolve_ticket(client: Client, token: str, ticket_id: int) -> Reply:
    return client.send(Call("POST", f"{TICKETS_PATH}/{ticket_id}/resolve", token=token))


def reopen_ticket(client: Client, token: str, ticket_id: int) -> Reply:
    return client.send(Call("POST", f"{TICKETS_PATH}/{ticket_id}/reopen", token=token))


def add_comment(client: Client, token: str, ticket_id: int, body: object) -> Reply:
    return client.send(
        Call("POST", f"{TICKETS_PATH}/{ticket_id}/comments", token=token, body=body)
    )


def list_comments(
    client: Client,
    token: str,
    ticket_id: int,
    query: Mapping[str, str] | None = None,
) -> Reply:
    return client.send(
        Call(
            "GET",
            f"{TICKETS_PATH}/{ticket_id}/comments",
            token=token,
            query=query or {},
        )
    )


def ticket_at_status(
    client: Client, opener_token: str, agent_token: str, status: str
) -> int:
    ticket_id = open_ticket(
        client, opener_token, {"title": "Printer on fire", "description": "smoke"}
    ).json[TICKET_ID_FIELD]
    if status in ("in_progress", "resolved"):
        take_ticket(client, agent_token, ticket_id)
    if status == "resolved":
        resolve_ticket(client, agent_token, ticket_id)
    return ticket_id


def ids_of(listed: Reply) -> list[int]:
    return [ticket[TICKET_ID_FIELD] for ticket in listed.json["tickets"]]


def listed_ticket(listed: Reply, ticket_id: int) -> dict[str, object]:
    return next(
        ticket
        for ticket in listed.json["tickets"]
        if ticket[TICKET_ID_FIELD] == ticket_id
    )


def comment_ids_of(listed: Reply) -> list[int]:
    return [comment[TICKET_ID_FIELD] for comment in listed.json["comments"]]


def every_page(
    fetch: Callable[[Mapping[str, str]], Reply], first_query: Mapping[str, str]
) -> list[Reply]:
    pages: list[Reply] = []
    query: Mapping[str, str] = first_query
    while True:
        page = fetch(query)
        pages.append(page)
        cursor = page.json["next_cursor"]
        if cursor is None:
            return pages
        query = {**first_query, "cursor": str(cursor)}


def utc_text(moment: datetime) -> str:
    return moment.strftime(UTC_TEXT_FORMAT)
