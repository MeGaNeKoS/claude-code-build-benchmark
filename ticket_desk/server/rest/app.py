import asyncio
import logging
import time
from contextlib import asynccontextmanager
from pathlib import Path
from uuid import uuid4

from fastapi import FastAPI, Request
from fastapi.responses import JSONResponse

from ticket_desk.infrastructure.credentials.argon2_credentials import Argon2Credentials
from ticket_desk.infrastructure.database.sqlite_database import DatabaseFailure, DatabaseUnavailable, SQLiteDatabase
from ticket_desk.repositories.identity.identity_repository import IdentityRepository
from ticket_desk.services.identity.service import IdentityService


logger = logging.getLogger("ticket_desk.access")


def create_app(settings) -> FastAPI:
    database = SQLiteDatabase(settings.database_path)
    identity = IdentityService(IdentityRepository(database), Argon2Credentials())

    @asynccontextmanager
    async def lifespan(app: FastAPI):
        migrations = Path(__file__).resolve().parents[3] / "migrations"
        await asyncio.to_thread(database.migrate, migrations)
        await asyncio.to_thread(identity.provision_agent, settings.agent_email, settings.agent_password, int(time.time() * 1000))
        app.state.ready = True
        logger.info("service_ready")
        try:
            yield
        finally:
            app.state.ready = False
            logger.info("service_shutdown")

    app = FastAPI(docs_url=None, redoc_url=None, openapi_url=None, lifespan=lifespan)
    app.state.ready = False

    @app.middleware("http")
    async def access_log(request: Request, call_next):
        request_id = str(uuid4())
        started = time.perf_counter()
        response = await call_next(request)
        response.headers["X-Request-ID"] = request_id
        route = request.scope.get("route")
        logger.info("http_request", extra={"request_id": request_id, "route": route.path if route else "unmatched", "status": response.status_code, "duration_ms": round((time.perf_counter() - started) * 1000, 3)})
        return response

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
