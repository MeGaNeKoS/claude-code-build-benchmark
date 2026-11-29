from fastapi import FastAPI, Request
from fastapi.exceptions import RequestValidationError
from starlette.exceptions import HTTPException as StarletteHTTPException
from starlette.responses import Response

from ticketdesk.server.rest.accounts.problems import accounts_problem
from ticketdesk.server.rest.accounts.routes import accounts_router
from ticketdesk.server.rest.body_limit import (
    BodyLimitMiddleware,
    BodyTooLargeError,
    answer_body_too_large,
)
from ticketdesk.server.rest.problem import problem_response
from ticketdesk.server.rest.request_context import (
    RequestLogMiddleware,
    new_request_id,
    request_id_of,
)
from ticketdesk.services.accounts.errors import AccountsError
from ticketdesk.services.accounts.service import AccountService


async def answer_with_problem(request: Request, error: Exception) -> Response:
    return problem_response(error, request_id_of(request.scope))


async def answer_with_accounts_problem(request: Request, error: Exception) -> Response:
    return problem_response(accounts_problem(error), request_id_of(request.scope))


def create_rest_app(accounts: AccountService) -> FastAPI:
    app = FastAPI(docs_url=None, redoc_url=None, openapi_url=None)
    app.add_middleware(BodyLimitMiddleware)
    app.add_middleware(RequestLogMiddleware, make_request_id=new_request_id)
    app.include_router(accounts_router(accounts))
    app.add_exception_handler(StarletteHTTPException, answer_with_problem)
    app.add_exception_handler(RequestValidationError, answer_with_problem)
    app.add_exception_handler(BodyTooLargeError, answer_body_too_large)
    app.add_exception_handler(AccountsError, answer_with_accounts_problem)
    app.add_exception_handler(Exception, answer_with_problem)
    return app
