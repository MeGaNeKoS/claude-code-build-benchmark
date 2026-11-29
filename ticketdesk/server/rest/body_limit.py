import re
from dataclasses import dataclass

from starlette.responses import Response
from starlette.types import ASGIApp, Message, Receive, Scope, Send

from ticketdesk.server.rest.problem import (
    PayloadTooLargeError,
    RequestInvalidError,
    problem_response,
)
from ticketdesk.server.rest.request_context import request_id_of

REQUEST_BODY_LIMIT_BYTES = 65536
CONTENT_LENGTH_HEADER_NAME = b"content-length"
CONTENT_LENGTH_PATTERN = re.compile(r"[0-9]+")


@dataclass
class BodyCount:
    received_bytes: int = 0
    exceeded: bool = False


class BodyLimitMiddleware:
    def __init__(self, app: ASGIApp) -> None:
        self.app = app

    async def __call__(self, scope: Scope, receive: Receive, send: Send) -> None:
        if scope["type"] != "http":
            await self.app(scope, receive, send)
            return
        declared_text = declared_content_length_text(scope)
        if declared_text is not None and not CONTENT_LENGTH_PATTERN.fullmatch(declared_text):
            await respond_with(scope, receive, send, RequestInvalidError("Content-Length header is not a non-negative integer"))
            return
        if declared_text is not None and int(declared_text) > REQUEST_BODY_LIMIT_BYTES:
            await respond_with(scope, receive, send, PayloadTooLargeError())
            return
        await self.run_within_limit(scope, receive, send)

    async def run_within_limit(self, scope: Scope, receive: Receive, send: Send) -> None:
        count = BodyCount()

        async def counting_receive() -> Message:
            message = await receive()
            if message["type"] == "http.request" and not count.exceeded:
                count.received_bytes += len(message.get("body", b""))
                count.exceeded = count.received_bytes > REQUEST_BODY_LIMIT_BYTES
                if count.exceeded:
                    return {"type": "http.disconnect"}
            return message

        response_started = False

        async def guarded_send(message: Message) -> None:
            nonlocal response_started
            if count.exceeded:
                return
            if message["type"] == "http.response.start":
                response_started = True
            await send(message)

        await self.app(scope, counting_receive, guarded_send)
        if count.exceeded and not response_started:
            await respond_with(scope, receive, send, PayloadTooLargeError())


def declared_content_length_text(scope: Scope) -> str | None:
    for name, value in scope["headers"]:
        if name == CONTENT_LENGTH_HEADER_NAME:
            text: str = value.decode("latin-1")
            return text.strip()
    return None


async def respond_with(scope: Scope, receive: Receive, send: Send, error: Exception) -> None:
    response: Response = problem_response(error, request_id_of(scope))
    await response(scope, receive, send)
