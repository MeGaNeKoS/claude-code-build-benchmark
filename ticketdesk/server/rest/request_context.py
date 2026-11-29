import logging
import re
import time
import uuid
from collections.abc import Callable, MutableMapping
from dataclasses import dataclass
from typing import Any

from starlette.types import ASGIApp, Message, Receive, Scope, Send

REQUEST_ID_SCOPE_KEY = "ticketdesk.request_id"
REQUEST_ID_HEADER_NAME = b"x-request-id"
REQUEST_ID_MAX_LENGTH = 64
REQUEST_ID_PATTERN = re.compile(rf"[A-Za-z0-9-]{{1,{REQUEST_ID_MAX_LENGTH}}}")
ACCESS_LOG_PATH_MAX_CHARS = 200
MILLISECONDS_PER_SECOND = 1000
UNKNOWN_STATUS_CODE = 500

logger = logging.getLogger(__name__)


@dataclass
class AccessOutcome:
    status_code: int = UNKNOWN_STATUS_CODE


def new_request_id() -> str:
    return str(uuid.uuid4())


def incoming_request_id(scope: Scope) -> str | None:
    for name, value in scope["headers"]:
        if name == REQUEST_ID_HEADER_NAME:
            candidate = value.decode("latin-1")
            return candidate if REQUEST_ID_PATTERN.fullmatch(candidate) else None
    return None


def with_request_id_header(headers: list[tuple[bytes, bytes]], request_id: str) -> list[tuple[bytes, bytes]]:
    kept = [(name, value) for name, value in headers if name != REQUEST_ID_HEADER_NAME]
    return [*kept, (REQUEST_ID_HEADER_NAME, request_id.encode("latin-1"))]


def route_template(scope: Scope) -> str:
    template = getattr(scope.get("route"), "path", None)
    if isinstance(template, str):
        return template
    return str(scope["path"])[:ACCESS_LOG_PATH_MAX_CHARS]


class RequestLogMiddleware:
    def __init__(self, app: ASGIApp, make_request_id: Callable[[], str]) -> None:
        self.app = app
        self.make_request_id = make_request_id

    async def __call__(self, scope: Scope, receive: Receive, send: Send) -> None:
        if scope["type"] != "http":
            await self.app(scope, receive, send)
            return
        request_id = incoming_request_id(scope) or self.make_request_id()
        scope[REQUEST_ID_SCOPE_KEY] = request_id
        outcome = AccessOutcome()
        started_at = time.perf_counter()

        async def send_with_request_id(message: Message) -> None:
            if message["type"] == "http.response.start":
                outcome.status_code = message["status"]
                message["headers"] = with_request_id_header(list(message.get("headers", [])), request_id)
            await send(message)

        try:
            await self.app(scope, receive, send_with_request_id)
        finally:
            elapsed_ms = (time.perf_counter() - started_at) * MILLISECONDS_PER_SECOND
            logger.info(
                "request handled",
                extra={
                    "method": scope["method"],
                    "route": route_template(scope),
                    "status": outcome.status_code,
                    "duration_ms": round(elapsed_ms, 3),
                    "request_id": request_id,
                },
            )


def request_id_of(scope: MutableMapping[str, Any]) -> str:
    request_id: str = scope[REQUEST_ID_SCOPE_KEY]
    return request_id
