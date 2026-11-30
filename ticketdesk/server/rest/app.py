from fastapi import FastAPI, Request
from fastapi.exceptions import RequestValidationError
from starlette.exceptions import HTTPException as StarletteHTTPException
from starlette.responses import Response

from ticketdesk.server.rest.accounts.problems import accounts_problem
from ticketdesk.server.rest.accounts.routes import accounts_router
from ticketdesk.server.rest.authentication import current_actor_dependency
from ticketdesk.server.rest.body_limit import (
    BodyLimitMiddleware,
    BodyTooLargeError,
    answer_body_too_large,
)
from ticketdesk.server.rest.problem import ProblemError, problem_response
from ticketdesk.server.rest.request_context import (
    RequestLogMiddleware,
    new_request_id,
    request_id_of,
)
from ticketdesk.server.rest.tickets.problems import tickets_problem
from ticketdesk.server.rest.tickets.routes import tickets_router
from ticketdesk.services.accounts.errors import AccountsError
from ticketdesk.services.accounts.service import AccountService
from ticketdesk.services.tickets.errors import TicketsError
from ticketdesk.services.tickets.service import TicketService


async def answer_with_problem(request: Request, error: Exception) -> Response:
    return problem_response(error, request_id_of(request.scope))


async def answer_with_accounts_problem(request: Request, error: Exception) -> Response:
    return problem_response(accounts_problem(error), request_id_of(request.scope))


async def answer_with_tickets_problem(request: Request, error: Exception) -> Response:
    return problem_response(tickets_problem(error), request_id_of(request.scope))


def create_rest_app(accounts: AccountService, tickets: TicketService) -> FastAPI:
    app = FastAPI(docs_url=None, redoc_url=None, openapi_url=None)
    app.add_middleware(BodyLimitMiddleware)
    app.add_middleware(RequestLogMiddleware, make_request_id=new_request_id)
    app.include_router(accounts_router(accounts))
    app.include_router(tickets_router(tickets, current_actor_dependency(accounts)))
    app.add_exception_handler(ProblemError, answer_with_problem)
    app.add_exception_handler(StarletteHTTPException, answer_with_problem)
    app.add_exception_handler(RequestValidationError, answer_with_problem)
    app.add_exception_handler(BodyTooLargeError, answer_body_too_large)
    app.add_exception_handler(AccountsError, answer_with_accounts_problem)
    app.add_exception_handler(TicketsError, answer_with_tickets_problem)
    app.add_exception_handler(Exception, answer_with_problem)
    return app
