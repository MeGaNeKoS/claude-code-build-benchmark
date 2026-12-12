import asyncio
import ipaddress
import logging
import time
from collections import defaultdict, deque
from contextlib import asynccontextmanager
from datetime import datetime, timezone
from pathlib import Path
from typing import Literal
from urllib.parse import urlencode
from uuid import UUID, uuid4

from fastapi import Depends, FastAPI, Header, Query, Request
from fastapi.exceptions import RequestValidationError
from fastapi.responses import JSONResponse, Response
from fastapi.openapi.utils import get_openapi
from pydantic import BaseModel, ConfigDict, StrictStr
from fastapi.security import HTTPAuthorizationCredentials, HTTPBearer
from starlette.exceptions import HTTPException as StarletteHTTPException

from ticket_desk.infrastructure.credentials.argon2_credentials import Argon2Credentials
from ticket_desk.infrastructure.database.sqlite_database import DatabaseFailure, DatabaseUnavailable, SQLiteDatabase
from ticket_desk.repositories.identity.identity_repository import IdentityRepository
from ticket_desk.services.identity.errors import IdentityError, InvalidCredentials, InvalidInput, SessionInvalid, SessionMissing
from ticket_desk.repositories.tickets.sqlite_ticket_repository import SQLiteTicketRepository
from ticket_desk.services.identity.service import IdentityService
from ticket_desk.services.identity.models import Actor
from ticket_desk.services.tickets.errors import TicketError, TicketInvalid
from ticket_desk.services.tickets.models import Comment, Ticket
from ticket_desk.services.tickets.service import TicketService
from ticket_desk.services.tickets.transitions import TicketAction
from ticket_desk.server.rest.pagination import decode_cursor, encode_cursor
from ticket_desk.server.rest.problems import problem_response
from ticket_desk.server.rest.request_boundary import RequestBoundaryMiddleware


logger = logging.getLogger("ticket_desk.access")
WINDOW_MS = 900000
MAX_ADMISSION_KEYS = 10000
IP_LIMIT = 30
EMAIL_LIMIT = 10


class CredentialsBody(BaseModel):
    model_config = ConfigDict(extra="forbid")
    email: StrictStr
    password: StrictStr


class TicketBody(BaseModel):
    model_config = ConfigDict(extra="forbid")
    title: StrictStr
    description: StrictStr


class CommentBody(BaseModel):
    model_config = ConfigDict(extra="forbid")
    body: StrictStr


class ProblemDetails(BaseModel):
    type: str
    title: str
    status: int
    detail: str
    instance: str
    code: str
    request_id: str
    errors: list[dict[str, str]]


class SignInResponse(BaseModel):
    access_token: str
    token_type: Literal["Bearer"]
    expires_at: str


class TicketResponse(BaseModel):
    id: str
    owner_id: str
    assignee_id: str | None
    title: str
    description: str
    status: Literal["open", "in_progress", "resolved", "closed"]
    created_at: str
    updated_at: str
    resolved_at: str | None
    closed_at: str | None


class CommentResponse(BaseModel):
    id: str
    ticket_id: str
    author_id: str
    body: str
    created_at: str


class TicketPageResponse(BaseModel):
    items: list[TicketResponse]
    next_cursor: str | None


class CommentPageResponse(BaseModel):
    items: list[CommentResponse]
    next_cursor: str | None


class HealthResponse(BaseModel):
    status: Literal["live", "ready"]


class Admission:
    def __init__(self):
        self.attempts: dict[tuple[str, str], deque[int]] = defaultdict(deque)

    def allow(self, key: tuple[str, str], now: int, limit: int) -> bool:
        for stale_key in [entry for entry, values in self.attempts.items() if not values or now - values[-1] >= WINDOW_MS]:
            del self.attempts[stale_key]
        values = self.attempts.get(key)
        if values is None:
            if len(self.attempts) >= MAX_ADMISSION_KEYS:
                return False
            values = deque()
            self.attempts[key] = values
        while values and now - values[0] >= WINDOW_MS:
            values.popleft()
        if len(values) >= limit:
            return False
        values.append(now)
        return True


PROBLEM_DESCRIPTIONS = {400: "Request input is invalid", 401: "Authentication is required or invalid", 403: "The caller is not permitted", 404: "The resource was not found", 405: "The method is not allowed", 408: "The request body deadline elapsed", 409: "The request conflicts with current state", 413: "The request body exceeds the size limit", 415: "The request media type is unsupported", 429: "The request limit was reached", 500: "The request failed unexpectedly", 503: "A required service is temporarily unavailable"}


def problem_responses(*statuses: int) -> dict[int, dict]:
    statuses = tuple(dict.fromkeys((405, *statuses)))
    response_headers = {"X-Request-ID": {"description": "Request correlation UUID", "schema": {"type": "string", "format": "uuid"}}, "Cache-Control": {"description": "Response is not stored by caches", "schema": {"type": "string", "example": "no-store"}}}
    responses = {}
    for status in statuses:
        headers = dict(response_headers)
        if status == 401:
            headers["WWW-Authenticate"] = {"description": "Bearer authentication challenge", "schema": {"type": "string", "example": "Bearer"}}
        if status == 405:
            headers["Allow"] = {"description": "Allowed methods", "schema": {"type": "string"}}
        if status in (429, 503):
            headers["Retry-After"] = {"description": "Seconds before retry", "schema": {"type": "string"}}
        responses[status] = {"model": ProblemDetails, "description": PROBLEM_DESCRIPTIONS[status], "headers": headers, "content": {"application/problem+json": {"schema": {"$ref": "#/components/schemas/ProblemDetails"}}}}
    return responses


def success_headers(extra: dict | None = None) -> dict:
    headers = {"X-Request-ID": {"description": "Request correlation UUID", "schema": {"type": "string", "format": "uuid"}}, "Cache-Control": {"description": "Response is not stored by caches", "schema": {"type": "string", "example": "no-store"}}}
    headers.update(extra or {})
    return headers


def create_app(settings) -> FastAPI:
    database = SQLiteDatabase(settings.database_path)
    clock = lambda: int(time.time() * 1000)
    credentials = Argon2Credentials()
    identity = IdentityService(IdentityRepository(database), credentials, clock)
    tickets = TicketService(SQLiteTicketRepository(database), clock, credentials.new_id)
    password_jobs = asyncio.Semaphore(2)
    admission = Admission()
    bearer_scheme = HTTPBearer(auto_error=False)

    @asynccontextmanager
    async def lifespan(app: FastAPI):
        migrations = Path(__file__).resolve().parents[3] / "migrations"
        await asyncio.to_thread(database.migrate, migrations)
        await asyncio.to_thread(identity.provision_agent, settings.agent_email, settings.agent_password)

        async def maintenance_loop(stop: asyncio.Event) -> None:
            while not stop.is_set():
                await asyncio.to_thread(run_maintenance_pass)
                try:
                    await asyncio.wait_for(stop.wait(), timeout=30)
                except TimeoutError:
                    continue

        def run_maintenance_pass() -> None:
            try:
                closed = tickets.maintain_due_tickets()
                deleted = identity.cleanup_expired_sessions(100)
                if closed or deleted:
                    logger.info("maintenance_completed", extra={"tickets_closed": closed, "sessions_deleted": deleted})
            except DatabaseUnavailable:
                logger.warning("maintenance_storage_unavailable", extra={"failure_type": "DatabaseUnavailable"})
            except DatabaseFailure:
                logger.error("maintenance_storage_failed", extra={"failure_type": "DatabaseFailure"})

        maintenance_stop = asyncio.Event()
        maintenance_task = asyncio.create_task(maintenance_loop(maintenance_stop))
        app.state.ready = True
        logger.info("service_ready")
        try:
            yield
        finally:
            app.state.ready = False
            maintenance_stop.set()
            await maintenance_task
            logger.info("service_shutdown")

    app = FastAPI(docs_url=None, redoc_url=None, openapi_url=None, lifespan=lifespan)
    app.state.ready = False
    app.state.identity = identity

    def build_openapi() -> dict:
        if app.openapi_schema is None:
            schema = get_openapi(title="Ticket Desk API", version="1.0.0", routes=app.routes)
            for path in schema["paths"].values():
                for operation in path.values():
                    operation.get("responses", {}).pop("422", None)
            app.openapi_schema = schema
        return app.openapi_schema

    app.openapi = build_openapi

    def problem(request: Request, status: int, code: str, title: str, detail: str, errors: list | None = None, headers: dict | None = None) -> JSONResponse:
        request_id = getattr(request.state, "request_id", str(uuid4()))
        return problem_response(request_id, status, code, title, detail, errors, headers)

    @app.exception_handler(IdentityError)
    async def identity_error(request: Request, error: IdentityError):
        mappings = {"invalid_credentials": (401, "Invalid credentials", "Email or password is incorrect", {"WWW-Authenticate": "Bearer"}), "authorization_invalid": (401, "Authorization invalid", "The bearer token is invalid or expired", {"WWW-Authenticate": "Bearer"}), "authorization_required": (401, "Authorization required", "A bearer token is required", {"WWW-Authenticate": "Bearer"}), "request_invalid": (400, "Request invalid", "The request is invalid", {}), "account_unavailable": (503, "Service unavailable", "The account store is unavailable", {"Retry-After": "1"})}
        status, title, detail, headers = mappings.get(error.code, (400, "Request invalid", "The request is invalid", {}))
        return problem(request, status, error.code, title, detail, headers=headers)

    @app.exception_handler(TicketError)
    async def ticket_error(request: Request, error: TicketError):
        mappings = {"ticket_not_found": (404, "Ticket not found", "The requested ticket was not found"), "request_invalid": (400, "Request invalid", "The request is invalid"), "permission_required": (403, "Permission required", "This action is not permitted"), "idempotency_conflict": (409, "Idempotency conflict", "The idempotency key was already used with different input"), "ticket_closed": (409, "Ticket closed", "A closed ticket cannot be changed"), "ticket_already_taken": (409, "Ticket already taken", "The ticket is already assigned"), "ticket_invalid_state": (409, "Ticket state invalid", "The action is not valid for the current ticket state"), "reopen_window_expired": (409, "Reopen window expired", "The ticket can no longer be reopened")}
        status, title, detail = mappings.get(error.code, (400, "Request invalid", "The request is invalid"))
        return problem(request, status, error.code, title, detail)

    @app.exception_handler(RequestValidationError)
    async def invalid_request(request: Request, error: RequestValidationError):
        fields = [{"name": ".".join(str(part) for part in item["loc"] if part != "body"), "reason": "invalid value"} for item in error.errors()]
        return problem(request, 400, "request_invalid", "Request invalid", "The request is invalid", fields)

    @app.exception_handler(StarletteHTTPException)
    async def framework_error(request: Request, error: StarletteHTTPException):
        if error.status_code == 404:
            return problem(request, 404, "not_found", "Not found", "The requested resource was not found")
        if error.status_code == 405:
            return problem(request, 405, "method_not_allowed", "Method not allowed", "The method is not allowed", headers={"Allow": error.headers.get("Allow", "") if error.headers else ""})
        return problem(request, error.status_code, "request_invalid", "Request invalid", "The request is invalid", headers=error.headers)

    @app.exception_handler(Exception)
    async def unexpected_error(request: Request, error: Exception):
        logger.error("request_failed", extra={"request_id": request.state.request_id, "failure_type": type(error).__name__})
        return problem(request, 500, "internal_error", "Internal error", "The request could not be completed")

    @app.exception_handler(DatabaseUnavailable)
    async def database_unavailable(request: Request, error: DatabaseUnavailable):
        return problem(request, 503, "storage_unavailable", "Service unavailable", "The account store is temporarily unavailable", headers={"Retry-After": "1"})

    @app.exception_handler(DatabaseFailure)
    async def database_failure(request: Request, error: DatabaseFailure):
        logger.error("storage_failed", extra={"request_id": request.state.request_id, "failure_type": "DatabaseFailure"})
        return problem(request, 500, "internal_error", "Internal error", "The request could not be completed")

    async def run_auth(function, *args):
        if password_jobs.locked():
            return False, None
        async with password_jobs:
            return True, await asyncio.to_thread(function, *args)

    def client_ip(request: Request) -> str:
        peer = request.client.host if request.client else "unknown"
        if settings.trusted_proxy_ip and peer == settings.trusted_proxy_ip:
            forwarded = request.headers.get("x-forwarded-for", "").split(",")[0].strip()
            try:
                return str(ipaddress.ip_address(forwarded))
            except ValueError:
                return peer
        return peer

    def admit(request: Request, operation: str, canonical_email: str | None = None) -> bool:
        now = int(time.time() * 1000)
        if not admission.allow((operation, "ip:" + client_ip(request)), now, IP_LIMIT):
            return False
        if canonical_email is not None and not admission.allow((operation, "email:" + canonical_email), now, EMAIL_LIMIT):
            return False
        return True

    async def authenticate(request: Request, credentials: HTTPAuthorizationCredentials | None = Depends(bearer_scheme)):
        authorization = request.headers.get("authorization", "")
        if not authorization:
            raise SessionMissing()
        if credentials is None:
            raise SessionInvalid()
        token = credentials.credentials
        if len(token) != 43 or any(character not in "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789_-" for character in token):
            raise SessionInvalid()
        return await asyncio.to_thread(identity.authenticate, token)

    app.state.authenticate = authenticate

    @app.post("/api/v1/auth/signup", status_code=202, response_class=Response, responses={**problem_responses(400, 408, 413, 415, 429, 500, 503), 202: {"description": "Empty response for each syntactically valid signup", "headers": success_headers()}})
    async def signup(body: CredentialsBody, request: Request) -> Response:
        canonical = identity.canonical_email(body.email)
        if not identity.valid_password(body.password):
            raise InvalidInput()
        if not admit(request, "signup", canonical):
            return problem(request, 429, "rate_limited", "Too many requests", "The request limit was reached", headers={"Retry-After": "900"})
        admitted, _ = await run_auth(identity.signup, canonical, body.password)
        if not admitted:
            return problem(request, 429, "rate_limited", "Too many requests", "Credential work is at capacity", headers={"Retry-After": "1"})
        return Response(status_code=202, headers={"Cache-Control": "no-store"})

    @app.post("/api/v1/auth/signin", response_model=SignInResponse, responses={**problem_responses(400, 401, 408, 413, 415, 429, 500, 503), 200: {"model": SignInResponse, "headers": success_headers()}})
    async def signin(body: CredentialsBody, request: Request) -> JSONResponse:
        canonical = identity.canonical_email(body.email)
        if not admit(request, "signin", canonical):
            return problem(request, 429, "rate_limited", "Too many requests", "The request limit was reached", headers={"Retry-After": "900"})
        admitted, result = await run_auth(identity.signin, canonical, body.password)
        if not admitted:
            return problem(request, 429, "rate_limited", "Too many requests", "Credential work is at capacity", headers={"Retry-After": "1"})
        result["expires_at"] = datetime.fromtimestamp(result["expires_at"] / 1000, timezone.utc).isoformat(timespec="milliseconds").replace("+00:00", "Z")
        return JSONResponse(result, headers={"Cache-Control": "no-store"})

    def parse_ticket_id(value: str) -> str:
        try:
            parsed = str(UUID(value))
        except ValueError as error:
            raise TicketInvalid() from error
        if parsed != value:
            raise TicketInvalid()
        return parsed

    def encode_time(value: int | None) -> str | None:
        if value is None:
            return None
        seconds, milliseconds = divmod(value, 1000)
        instant = datetime.fromtimestamp(seconds, timezone.utc).replace(microsecond=milliseconds * 1000)
        return instant.isoformat(timespec="milliseconds").replace("+00:00", "Z")

    def ticket_json(ticket: Ticket) -> dict:
        return {"id": ticket.id, "owner_id": ticket.owner_id, "assignee_id": ticket.assignee_id, "title": ticket.title, "description": ticket.description, "status": ticket.status, "created_at": encode_time(ticket.created_at), "updated_at": encode_time(ticket.updated_at), "resolved_at": encode_time(ticket.resolved_at), "closed_at": encode_time(ticket.closed_at)}

    def comment_json(comment: Comment) -> dict:
        return {"id": comment.id, "ticket_id": comment.ticket_id, "author_id": comment.author_id, "body": comment.body, "created_at": encode_time(comment.created_at)}

    def cursor_scope(actor: Actor, collection: str, ticket_id: str | None = None) -> str:
        owner_id = tickets.owner_scope(actor)
        audience = owner_id if owner_id is not None else "all"
        suffix = f":{ticket_id}" if ticket_id is not None else ""
        return f"{collection}:{audience}{suffix}"

    def parse_cursor(value: str | None, scope: str) -> tuple[int, str] | None:
        if value is None:
            return None
        try:
            cursor = decode_cursor(value, scope)
        except ValueError as error:
            raise TicketInvalid() from error
        return cursor.timestamp, cursor.identifier

    def page_headers(scope: str, timestamp: int, identifier: str, path: str, limit: int) -> dict[str, str]:
        cursor_value = encode_cursor(scope, timestamp, identifier)
        query = urlencode({"limit": limit, "cursor": cursor_value})
        return {"Link": f"<{path}?{query}>; rel=\"next\""}

    @app.post("/api/v1/tickets", response_model=TicketResponse, responses={**problem_responses(400, 401, 403, 408, 409, 413, 415, 429, 500, 503), 200: {"model": TicketResponse, "description": "Existing ticket returned for a matching idempotency key", "headers": success_headers({"Location": {"schema": {"type": "string"}}})}, 201: {"model": TicketResponse, "headers": success_headers({"Location": {"schema": {"type": "string"}}})}})
    async def create_ticket(body: TicketBody, request: Request, idempotency_key: UUID = Header(alias="Idempotency-Key"), actor: Actor = Depends(authenticate)) -> JSONResponse:
        key = str(idempotency_key)
        ticket, replayed = await asyncio.to_thread(tickets.create_ticket, actor, key, body.title, body.description)
        return JSONResponse(ticket_json(ticket), status_code=200 if replayed else 201, headers={"Location": f"/api/v1/tickets/{ticket.id}"})

    @app.get("/api/v1/tickets", response_model=TicketPageResponse, responses={**problem_responses(400, 401, 413, 429, 500, 503), 200: {"model": TicketPageResponse, "headers": success_headers({"Link": {"description": "Relative URL for the next page when present", "schema": {"type": "string"}}})}})
    async def list_tickets(request: Request, limit: int = Query(default=25, ge=1, le=100), cursor: str | None = Query(default=None), actor: Actor = Depends(authenticate)) -> JSONResponse:
        scope = cursor_scope(actor, "tickets")
        page = await asyncio.to_thread(tickets.ticket_page, actor, limit, parse_cursor(cursor, scope))
        headers = {}
        next_cursor = None
        if page.has_more:
            last = page.items[-1]
            next_cursor = encode_cursor(scope, last.created_at, last.id)
            headers = page_headers(scope, last.created_at, last.id, "/api/v1/tickets", limit)
        return JSONResponse({"items": [ticket_json(ticket) for ticket in page.items], "next_cursor": next_cursor}, headers=headers)

    @app.get("/api/v1/tickets/{ticket_id}", response_model=TicketResponse, responses={**problem_responses(400, 401, 404, 413, 429, 500, 503), 200: {"model": TicketResponse, "headers": success_headers()}})
    async def get_ticket(ticket_id: str, actor: Actor = Depends(authenticate)) -> JSONResponse:
        ticket = await asyncio.to_thread(tickets.ticket, actor, parse_ticket_id(ticket_id))
        return JSONResponse(ticket_json(ticket))

    @app.post("/api/v1/tickets/{ticket_id}/comments", response_model=CommentResponse, responses={**problem_responses(400, 401, 403, 404, 408, 409, 413, 415, 429, 500, 503), 200: {"model": CommentResponse, "description": "Existing comment returned for a matching idempotency key", "headers": success_headers()}, 201: {"model": CommentResponse, "headers": success_headers()}})
    async def create_comment(ticket_id: str, body: CommentBody, idempotency_key: UUID = Header(alias="Idempotency-Key"), actor: Actor = Depends(authenticate)) -> JSONResponse:
        comment, replayed = await asyncio.to_thread(tickets.create_comment, actor, parse_ticket_id(ticket_id), str(idempotency_key), body.body)
        return JSONResponse(comment_json(comment), status_code=200 if replayed else 201)

    @app.get("/api/v1/tickets/{ticket_id}/comments", response_model=CommentPageResponse, responses={**problem_responses(400, 401, 404, 413, 429, 500, 503), 200: {"model": CommentPageResponse, "headers": success_headers({"Link": {"description": "Relative URL for the next page when present", "schema": {"type": "string"}}})}})
    async def list_comments(ticket_id: str, limit: int = Query(default=25, ge=1, le=100), cursor: str | None = Query(default=None), actor: Actor = Depends(authenticate)) -> JSONResponse:
        parsed_id = parse_ticket_id(ticket_id)
        scope = cursor_scope(actor, "comments", parsed_id)
        page = await asyncio.to_thread(tickets.comment_page, actor, parsed_id, limit, parse_cursor(cursor, scope))
        headers = {}
        next_cursor = None
        if page.has_more:
            last = page.items[-1]
            next_cursor = encode_cursor(scope, last.created_at, last.id)
            headers = page_headers(scope, last.created_at, last.id, f"/api/v1/tickets/{parsed_id}/comments", limit)
        return JSONResponse({"items": [comment_json(comment) for comment in page.items], "next_cursor": next_cursor}, headers=headers)

    @app.post("/api/v1/tickets/{ticket_id}/take", response_model=TicketResponse, responses={**problem_responses(400, 401, 403, 404, 409, 413, 429, 500, 503), 200: {"model": TicketResponse, "headers": success_headers()}})
    async def take_ticket(ticket_id: str, actor: Actor = Depends(authenticate)) -> JSONResponse:
        ticket = await asyncio.to_thread(tickets.transition, actor, parse_ticket_id(ticket_id), TicketAction.TAKE)
        return JSONResponse(ticket_json(ticket))

    @app.post("/api/v1/tickets/{ticket_id}/resolve", response_model=TicketResponse, responses={**problem_responses(400, 401, 403, 404, 409, 413, 429, 500, 503), 200: {"model": TicketResponse, "headers": success_headers()}})
    async def resolve_ticket(ticket_id: str, actor: Actor = Depends(authenticate)) -> JSONResponse:
        ticket = await asyncio.to_thread(tickets.transition, actor, parse_ticket_id(ticket_id), TicketAction.RESOLVE)
        return JSONResponse(ticket_json(ticket))

    @app.post("/api/v1/tickets/{ticket_id}/reopen", response_model=TicketResponse, responses={**problem_responses(400, 401, 403, 404, 409, 413, 429, 500, 503), 200: {"model": TicketResponse, "headers": success_headers()}})
    async def reopen_ticket(ticket_id: str, actor: Actor = Depends(authenticate)) -> JSONResponse:
        ticket = await asyncio.to_thread(tickets.transition, actor, parse_ticket_id(ticket_id), TicketAction.REOPEN)
        return JSONResponse(ticket_json(ticket))

    @app.get("/health/live", response_model=HealthResponse, responses={**problem_responses(429), 200: {"model": HealthResponse, "headers": success_headers()}})
    async def live() -> dict[str, str]:
        return {"status": "live"}

    @app.get("/health/ready", response_model=HealthResponse, responses={**problem_responses(429, 503), 200: {"model": HealthResponse, "headers": success_headers()}})
    async def ready(request: Request) -> JSONResponse:
        try:
            available = await asyncio.to_thread(database.ready)
        except DatabaseUnavailable:
            logger.info("readiness_unavailable", extra={"failure_type": "DatabaseUnavailable"})
            available = False
        except DatabaseFailure:
            logger.error("readiness_failed", extra={"failure_type": "DatabaseFailure"})
            available = False
        if not available:
            return problem(request, 503, "storage_unavailable", "Service unavailable", "The account store is temporarily unavailable", headers={"Retry-After": "1"})
        return JSONResponse({"status": "ready"})

    return RequestBoundaryMiddleware(app, logger, max_in_flight=32)

