import logging
import time
from uuid import uuid4

from fastapi import FastAPI, Request
from fastapi.responses import JSONResponse


logger = logging.getLogger("ticket_desk.access")


def create_app() -> FastAPI:
    app = FastAPI(docs_url=None, redoc_url=None, openapi_url=None)
    app.state.ready = False

    @app.on_event("startup")
    async def startup() -> None:
        app.state.ready = True

    @app.on_event("shutdown")
    async def shutdown() -> None:
        app.state.ready = False
        logger.info("service_shutdown")

    @app.middleware("http")
    async def access_log(request: Request, call_next):
        request_id = str(uuid4())
        started = time.perf_counter()
        response = await call_next(request)
        response.headers["X-Request-ID"] = request_id
        logger.info("http_request", extra={"request_id": request_id, "route": request.scope.get("route").path if request.scope.get("route") else "unmatched", "status": response.status_code, "duration_ms": round((time.perf_counter() - started) * 1000, 3)})
        return response

    @app.get("/health/live")
    async def live() -> dict[str, str]:
        return {"status": "live"}

    @app.get("/health/ready")
    async def ready() -> JSONResponse:
        if not app.state.ready:
            return JSONResponse({"status": "unavailable"}, status_code=503)
        return JSONResponse({"status": "unavailable"}, status_code=503)

    return app
