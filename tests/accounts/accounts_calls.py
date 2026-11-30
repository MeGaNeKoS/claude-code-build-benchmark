from datetime import datetime

from tests.support.client import Call, Client, Reply

TICKETS_PATH = "/tickets"
AUTHORIZATION_HEADER = "Authorization"


def list_tickets_with_authorization(client: Client, authorization: str | None) -> Reply:
    headers = {} if authorization is None else {AUTHORIZATION_HEADER: authorization}
    return client.send(Call("GET", TICKETS_PATH, headers=headers))


def parse_timestamp(text: str) -> datetime:
    return datetime.fromisoformat(text)
