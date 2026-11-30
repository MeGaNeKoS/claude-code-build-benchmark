from dataclasses import dataclass

from tests.support.client import Call, Client, Reply
from tests.support.service import AGENT_EMAIL, AGENT_PASSWORD

SIGN_UP_PATH = "/accounts"
SIGN_IN_PATH = "/sessions"
CREATED_STATUS = 201


@dataclass(frozen=True)
class Customer:
    id: int
    token: str


def sign_up(client: Client, body: object) -> Reply:
    return client.send(Call("POST", SIGN_UP_PATH, body=body))


def sign_in(client: Client, email: str, password: str) -> Reply:
    return client.send(
        Call("POST", SIGN_IN_PATH, body={"email": email, "password": password})
    )


def new_customer(client: Client, email: str, password: str) -> Customer:
    signed_up = _answered_created(
        sign_up(client, {"email": email, "password": password})
    )
    token = _answered_created(sign_in(client, email, password)).json["token"]
    return Customer(id=signed_up.json["id"], token=token)


def agent_token(client: Client) -> str:
    return _answered_created(sign_in(client, AGENT_EMAIL, AGENT_PASSWORD)).json["token"]


def _answered_created(reply: Reply) -> Reply:
    if reply.status != CREATED_STATUS:
        raise RuntimeError(
            f"expected {CREATED_STATUS}, got {reply.status}: {reply.json}"
        )
    return reply
