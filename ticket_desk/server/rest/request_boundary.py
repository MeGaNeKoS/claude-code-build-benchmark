import asyncio
import json
import logging
import re
from time import perf_counter
from uuid import uuid4

from starlette.responses import JSONResponse

from ticket_desk.server.rest.problems import problem_response


MAX_REQUEST_BYTES = 32768
BODY_DEADLINE_SECONDS = 10
JSON_ENDPOINTS = {"/api/v1/auth/signup", "/api/v1/auth/signin", "/api/v1/tickets"}
COMMENT_ENDPOINT = re.compile(r"/api/v1/tickets/[^/]+/comments\Z")


class RequestRefusal(Exception):
    def __init__(self, status: int, code: str, title: str, detail: str, reason: str, headers: dict | None = None):
        self.status = status
        self.code = code
        self.title = title
        self.detail = detail
        self.reason = reason
        self.headers = headers or {}


class RequestBoundaryMiddleware:
    def __init__(self, app, logger: logging.Logger, max_in_flight: int = 32):
        self.app = app
        self.logger = logger
        self.admission = asyncio.Semaphore(max_in_flight)

    async def __call__(self, scope, receive, send) -> None:
        if scope["type"] != "http":
            await self.app(scope, receive, send)
            return
        request_id = str(uuid4())
        scope.setdefault("state", {})["request_id"] = request_id
        started = perf_counter()
        if self.admission.locked():
            await self.reject(scope, receive, send, request_id, RequestRefusal(429, "rate_limited", "Too many requests", "The application is at capacity", "application_capacity", {"Retry-After": "1", "Connection": "close"}))
            return
        await self.admission.acquire()
        async def send_with_metadata(message):
            if message["type"] == "http.response.start":
                route = scope.get("route")
                route_name = getattr(route, "path", "unmatched")
                self.logger.info("http_request", extra={"request_id": request_id, "route": route_name, "status": message["status"], "duration_ms": round((perf_counter() - started) * 1000, 3)})
                message = self.add_response_headers(message, request_id)
            await send(message)

        try:
            headers = self.request_headers(scope)
            content_length = self.content_length(headers)
            if content_length is not None and b"transfer-encoding" in headers:
                raise RequestRefusal(400, "request_invalid", "Request invalid", "The request is invalid", "ambiguous_body_framing", {"Connection": "close"})
            if content_length is not None and content_length > MAX_REQUEST_BYTES:
                raise RequestRefusal(413, "payload_too_large", "Payload too large", "The request body exceeds the allowed size", "declared_body_limit", {"Connection": "close"})
            if self.expects_json(scope):
                self.validate_json_content_type(headers)
                body = await self.receive_json_body(receive, content_length)
                if body is None:
                    return
                self.validate_json(body)
                replayed = False

                async def replay_receive():
                    nonlocal replayed
                    if replayed:
                        return await receive()
                    replayed = True
                    return {"type": "http.request", "body": body, "more_body": False}

                await self.app(scope, replay_receive, send_with_metadata)
            else:
                await self.app(scope, receive, send_with_metadata)
        except RequestRefusal as refusal:
            await self.reject(scope, receive, send_with_metadata, request_id, refusal)
        finally:
            self.admission.release()

    def request_headers(self, scope) -> dict[bytes, list[bytes]]:
        collected: dict[bytes, list[bytes]] = {}
        for name, value in scope.get("headers", []):
            collected.setdefault(name.lower(), []).append(value)
        return collected

    def content_length(self, headers: dict[bytes, list[bytes]]) -> int | None:
        values = headers.get(b"content-length", [])
        if not values:
            return None
        if len(values) != 1:
            raise RequestRefusal(400, "request_invalid", "Request invalid", "The request is invalid", "duplicate_content_length", {"Connection": "close"})
        try:
            encoded_length = values[0].decode("ascii")
        except (UnicodeDecodeError, ValueError) as error:
            raise RequestRefusal(400, "request_invalid", "Request invalid", "The request is invalid", "invalid_content_length", {"Connection": "close"}) from error
        if not encoded_length.isdecimal():
            raise RequestRefusal(400, "request_invalid", "Request invalid", "The request is invalid", "invalid_content_length", {"Connection": "close"})
        return int(encoded_length)

    def expects_json(self, scope) -> bool:
        if scope["method"].upper() != "POST":
            return False
        path = scope.get("path", "")
        return path in JSON_ENDPOINTS or COMMENT_ENDPOINT.fullmatch(path) is not None

    def validate_json_content_type(self, headers: dict[bytes, list[bytes]]) -> None:
        values = headers.get(b"content-type", [])
        if len(values) != 1:
            raise RequestRefusal(415, "unsupported_media_type", "Unsupported media type", "The request must use application/json with UTF-8", "invalid_content_type", {"Connection": "close"})
        try:
            parts = values[0].decode("ascii").split(";")
        except UnicodeDecodeError as error:
            raise RequestRefusal(415, "unsupported_media_type", "Unsupported media type", "The request must use application/json with UTF-8", "invalid_content_type", {"Connection": "close"}) from error
        media_type = parts[0].strip().lower()
        parameters = [part.strip().split("=", 1) for part in parts[1:]]
        if any(len(part) != 2 or part[0].strip().lower() != "charset" for part in parameters):
            raise RequestRefusal(415, "unsupported_media_type", "Unsupported media type", "The request must use application/json with UTF-8", "invalid_content_type", {"Connection": "close"})
        charsets = [part[1].strip().strip('"').lower() for part in parameters]
        if media_type != "application/json" or len(charsets) > 1 or charsets and charsets[0] != "utf-8":
            raise RequestRefusal(415, "unsupported_media_type", "Unsupported media type", "The request must use application/json with UTF-8", "invalid_content_type", {"Connection": "close"})

    async def receive_json_body(self, receive, content_length: int | None) -> bytes | None:
        deadline = asyncio.get_running_loop().time() + BODY_DEADLINE_SECONDS
        body = bytearray()
        while True:
            remaining = deadline - asyncio.get_running_loop().time()
            if remaining <= 0:
                raise self.body_timeout()
            try:
                message = await asyncio.wait_for(receive(), timeout=remaining)
            except TimeoutError as error:
                raise self.body_timeout() from error
            if message["type"] == "http.disconnect":
                return None
            if message["type"] != "http.request":
                continue
            chunk = message.get("body", b"")
            if len(body) + len(chunk) > MAX_REQUEST_BYTES:
                raise RequestRefusal(413, "payload_too_large", "Payload too large", "The request body exceeds the allowed size", "streamed_body_limit", {"Connection": "close"})
            body.extend(chunk)
            if not message.get("more_body", False):
                if content_length is not None and len(body) != content_length:
                    raise RequestRefusal(400, "request_invalid", "Request invalid", "The request is invalid", "content_length_mismatch", {"Connection": "close"})
                return bytes(body)

    def body_timeout(self) -> RequestRefusal:
        return RequestRefusal(408, "request_timeout", "Request timeout", "The request body was not received in time", "body_deadline", {"Connection": "close"})

    def validate_json(self, body: bytes) -> None:
        try:
            json.loads(body.decode("utf-8"), object_pairs_hook=self.unique_object, parse_constant=self.reject_constant)
        except (UnicodeDecodeError, json.JSONDecodeError, ValueError) as error:
            raise RequestRefusal(400, "request_invalid", "Request invalid", "The request is invalid", "invalid_json") from error

    def unique_object(self, pairs: list[tuple[str, object]]) -> dict[str, object]:
        result = {}
        for key, value in pairs:
            if key in result:
                raise ValueError("duplicate JSON object member")
            result[key] = value
        return result

    def reject_constant(self, value: str):
        raise ValueError("nonstandard JSON constant")

    def add_response_headers(self, message, request_id: str):
        response_headers = [(name, value) for name, value in message.get("headers", []) if name.lower() not in (b"x-request-id", b"cache-control")]
        response_headers.extend(((b"x-request-id", request_id.encode("ascii")), (b"cache-control", b"no-store")))
        return {**message, "headers": response_headers}

    async def reject(self, scope, receive, send, request_id: str, refusal: RequestRefusal) -> None:
        self.logger.warning("request_rejected", extra={"request_id": request_id, "status": refusal.status, "code": refusal.code, "reason": refusal.reason})
        response = problem_response(request_id, refusal.status, refusal.code, refusal.title, refusal.detail, headers=refusal.headers)
        await response(scope, receive, send)
