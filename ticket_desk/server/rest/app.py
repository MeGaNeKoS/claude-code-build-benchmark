import asyncio
import ipaddress
import logging
import time
from collections import defaultdict, deque
from contextlib import asynccontextmanager
from datetime import datetime, timezone
from pathlib import Path
from uuid import uuid4

from fastapi import Depends, FastAPI, Request
from fastapi.exceptions import RequestValidationError
from fastapi.responses import JSONResponse, Response
from pydantic import BaseModel, ConfigDict
from starlette.exceptions import HTTPException as StarletteHTTPException

from ticket_desk.infrastructure.credentials.argon2_credentials import Argon2Credentials
from ticket_desk.infrastructure.database.sqlite_database import DatabaseFailure, DatabaseUnavailable, SQLiteDatabase
from ticket_desk.repositories.identity.identity_repository import IdentityRepository
from ticket_desk.services.identity.errors import IdentityError, InvalidCredentials, InvalidInput, SessionInvalid, SessionMissing
from ticket_desk.services.identity.service import IdentityService


logger = logging.getLogger("ticket_desk.access")
WINDOW_MS = 900000
MAX_ADMISSION_KEYS = 10000
IP_LIMIT = 30
EMAIL_LIMIT = 10


class CredentialsBody(BaseModel):
    model_config = ConfigDict(extra="forbid")
    email: str
    password: str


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


def create_app(settings) -> FastAPI:
    database = SQLiteDatabase(settings.database_path)
    identity = IdentityService(IdentityRepository(database), Argon2Credentials(), lambda: int(time.time() * 1000))
    password_jobs = asyncio.Semaphore(2)
    admission = Admission()

    @asynccontextmanager
    async def lifespan(app: FastAPI):
        migrations = Path(__file__).resolve().parents[3] / "migrations"
        await asyncio.to_thread(database.migrate, migrations)
        await asyncio.to_thread(identity.provision_agent, settings.agent_email, settings.agent_password)
        app.state.ready = True
        logger.info("service_ready")
        try:
            yield
        finally:
            app.state.ready = False
            logger.info("service_shutdown")

    app = FastAPI(docs_url=None, redoc_url=None, openapi_url=None, lifespan=lifespan)
    app.state.ready = False
    app.state.identity = identity

    def problem(request: Request, status: int, code: str, title: str, detail: str, errors: list | None = None, headers: dict | None = None) -> JSONResponse:
        request_id = getattr(request.state, "request_id", str(uuid4()))
        payload = {"type": f"urn:ticket-desk:problem:{code.replace('_', '-')}", "title": title, "status": status, "detail": detail, "instance": f"/problems/{request_id}", "code": code, "request_id": request_id, "errors": errors or []}
        response_headers = {"Cache-Control": "no-store"}
        response_headers.update(headers or {})
        return JSONResponse(payload, status_code=status, media_type="application/problem+json", headers=response_headers)

    @app.middleware("http")
    async def request_context(request: Request, call_next):
        request.state.request_id = str(uuid4())
        started = time.perf_counter()
        response = await call_next(request)
        route = request.scope.get("route")
        logger.info("http_request", extra={"request_id": request.state.request_id, "route": route.path if route else "unmatched", "status": response.status_code, "duration_ms": round((time.perf_counter() - started) * 1000, 3)})
        response.headers["X-Request-ID"] = request.state.request_id
        response.headers["Cache-Control"] = "no-store"
        return response

    @app.exception_handler(IdentityError)
    async def identity_error(request: Request, error: IdentityError):
        mappings = {"invalid_credentials": (401, "Invalid credentials", "Email or password is incorrect", {"WWW-Authenticate": "Bearer"}), "authorization_invalid": (401, "Authorization invalid", "The bearer token is invalid or expired", {"WWW-Authenticate": "Bearer"}), "authorization_required": (401, "Authorization required", "A bearer token is required", {"WWW-Authenticate": "Bearer"}), "request_invalid": (400, "Request invalid", "The request is invalid", {}), "account_unavailable": (503, "Service unavailable", "The account store is unavailable", {"Retry-After": "1"})}
        status, title, detail, headers = mappings.get(error.code, (400, "Request invalid", "The request is invalid", {}))
        return problem(request, status, error.code, title, detail, headers=headers)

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

    async def authenticate(request: Request):
        authorization = request.headers.get("authorization", "")
        scheme, separator, token = authorization.partition(" ")
        if not separator:
            raise SessionMissing()
        if scheme.lower() != "bearer" or len(token) != 43 or any(character not in "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789_-" for character in token):
            raise SessionInvalid()
        return await asyncio.to_thread(identity.authenticate, token)

    app.state.authenticate = authenticate

    @app.post("/api/v1/auth/signup", status_code=202)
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

    @app.post("/api/v1/auth/signin")
    async def signin(body: CredentialsBody, request: Request) -> JSONResponse:
        canonical = identity.canonical_email(body.email)
        if not admit(request, "signin", canonical):
            return problem(request, 429, "rate_limited", "Too many requests", "The request limit was reached", headers={"Retry-After": "900"})
        admitted, result = await run_auth(identity.signin, canonical, body.password)
        if not admitted:
            return problem(request, 429, "rate_limited", "Too many requests", "Credential work is at capacity", headers={"Retry-After": "1"})
        result["expires_at"] = datetime.fromtimestamp(result["expires_at"] / 1000, timezone.utc).isoformat(timespec="milliseconds").replace("+00:00", "Z")
        return JSONResponse(result, headers={"Cache-Control": "no-store"})

    @app.get("/health/live")
    async def live() -> dict[str, str]:
        return {"status": "live"}

    @app.get("/health/ready")
    async def ready() -> JSONResponse:
        try:
            available = await asyncio.to_thread(database.ready)
        except DatabaseUnavailable:
            logger.info("readiness_unavailable", extra={"failure_type": "DatabaseUnavailable"})
            available = False
        except DatabaseFailure:
            logger.error("readiness_failed", extra={"failure_type": "DatabaseFailure"})
            available = False
        if not available:
            return JSONResponse({"status": "unavailable"}, status_code=503)
        return JSONResponse({"status": "ready"})

    return app

