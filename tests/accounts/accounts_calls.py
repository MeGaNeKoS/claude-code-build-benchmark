from datetime import datetime

from tests.support.client import Call, Client, Reply

SIGN_UP_PATH = "/accounts"
SIGN_IN_PATH = "/sessions"
TICKETS_PATH = "/tickets"
AUTHORIZATION_HEADER = "Authorization"


def sign_up(client: Client, body: object) -> Reply:
    return client.send(Call("POST", SIGN_UP_PATH, body=body))


def sign_in(client: Client, email: str, password: str) -> Reply:
    return client.send(
        Call("POST", SIGN_IN_PATH, body={"email": email, "password": password})
    )


def list_tickets_with_authorization(client: Client, authorization: str | None) -> Reply:
    headers = {} if authorization is None else {AUTHORIZATION_HEADER: authorization}
    return client.send(Call("GET", TICKETS_PATH, headers=headers))


def parse_timestamp(text: str) -> datetime:
    return datetime.fromisoformat(text)
