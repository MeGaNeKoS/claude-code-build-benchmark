from datetime import datetime

from fastapi import APIRouter
from pydantic import BaseModel, StrictStr

from ticketdesk.services.accounts.accounts import (
    IssuedSession,
    User,
    parse_email,
    parse_password,
)
from ticketdesk.services.accounts.service import AccountService

CREATED_STATUS = 201
TOKEN_TYPE = "Bearer"


class SignUpRequest(BaseModel):
    email: StrictStr
    password: StrictStr


class SignInRequest(BaseModel):
    email: StrictStr
    password: StrictStr


class AccountResponse(BaseModel):
    id: int
    email: str
    role: str
    created_at: datetime


class SessionResponse(BaseModel):
    token: str
    token_type: str
    expires_at: datetime


def account_response(user: User) -> AccountResponse:
    return AccountResponse(
        id=user.id,
        email=user.email.value,
        role=user.role.value,
        created_at=user.created_at,
    )


def session_response(issued: IssuedSession) -> SessionResponse:
    return SessionResponse(
        token=issued.token,
        token_type=TOKEN_TYPE,
        expires_at=issued.expires_at,
    )


def accounts_router(accounts: AccountService) -> APIRouter:
    router = APIRouter()

    @router.post(
        "/accounts", status_code=CREATED_STATUS, response_model=AccountResponse
    )
    def sign_up(body: SignUpRequest) -> AccountResponse:
        email = parse_email(body.email)
        password = parse_password(body.password)
        user = accounts.sign_up(email, password)
        return account_response(user)

    @router.post(
        "/sessions", status_code=CREATED_STATUS, response_model=SessionResponse
    )
    def sign_in(body: SignInRequest) -> SessionResponse:
        issued = accounts.sign_in(body.email, body.password)
        return session_response(issued)

    return router
