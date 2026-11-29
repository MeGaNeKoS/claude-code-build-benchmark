from collections.abc import Callable
from typing import Annotated

from fastapi import Header

from ticketdesk.server.rest.problem import (
    AuthorizationInvalidError,
    AuthorizationRequiredError,
)
from ticketdesk.services.accounts.accounts import Actor
from ticketdesk.services.accounts.service import AccountService

BEARER_SCHEME = "bearer"


def bearer_token(authorization: str | None) -> str:
    if authorization is None:
        raise AuthorizationRequiredError()
    scheme, _, token = authorization.partition(" ")
    if scheme.lower() != BEARER_SCHEME or not token or token != token.strip():
        raise AuthorizationInvalidError()
    return token


def current_actor_dependency(accounts: AccountService) -> Callable[..., Actor]:
    def current_actor(
        authorization: Annotated[str | None, Header()] = None,
    ) -> Actor:
        return accounts.authenticate(bearer_token(authorization))

    return current_actor
