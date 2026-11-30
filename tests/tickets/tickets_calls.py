from collections.abc import Callable, Mapping

from tests.support.client import Call, Client, Reply

TICKETS_PATH = "/tickets"
TICKET_ID_FIELD = "id"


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


def ids_of(listed: Reply) -> list[int]:
    return [ticket[TICKET_ID_FIELD] for ticket in listed.json["tickets"]]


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
