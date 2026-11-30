from collections.abc import Mapping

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


def ids_of(listed: Reply) -> list[int]:
    return [ticket[TICKET_ID_FIELD] for ticket in listed.json["tickets"]]
