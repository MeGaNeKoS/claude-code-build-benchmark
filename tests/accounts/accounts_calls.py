from tests.support.client import Call, Client, Reply

SIGN_UP_PATH = "/accounts"
SIGN_IN_PATH = "/sessions"


def sign_up(client: Client, body: object) -> Reply:
    return client.send(Call("POST", SIGN_UP_PATH, body=body))


def sign_in(client: Client, email: str, password: str) -> Reply:
    return client.send(
        Call("POST", SIGN_IN_PATH, body={"email": email, "password": password})
    )
