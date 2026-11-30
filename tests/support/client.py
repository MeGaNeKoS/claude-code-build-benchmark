import http.client
import json
import urllib.error
import urllib.request
from collections.abc import Mapping
from dataclasses import dataclass, field
from pathlib import Path
from typing import Any
from urllib.parse import urlencode, urlsplit, urlunsplit

REQUEST_TIMEOUT_SECONDS = 30.0
JSON_CONTENT_TYPE = "application/json"
AUTHORIZATION_HEADER = "Authorization"
BEARER_PREFIX = "Bearer "
CHUNK_BYTES = 8192


@dataclass(frozen=True)
class Call:
    method: str
    path: str
    body: object = None
    token: str | None = None
    query: Mapping[str, str] = field(default_factory=dict)
    headers: Mapping[str, str] = field(default_factory=dict)


@dataclass(frozen=True)
class RawCall:
    method: str
    path: str
    body: bytes | None = None
    token: str | None = None
    headers: Mapping[str, str] = field(default_factory=dict)
    chunked: bool = False


@dataclass(frozen=True)
class Reply:
    status: int
    headers: Mapping[str, str]
    json: Any


class Client:
    def __init__(self, base_url: str, database_path: Path) -> None:
        self._base_url = base_url
        self.database_path = database_path

    def send_raw(self, call: RawCall) -> Reply:
        base = urlsplit(self._base_url)
        connection = http.client.HTTPConnection(
            base.hostname, base.port, timeout=REQUEST_TIMEOUT_SECONDS
        )
        try:
            body: Any = call.body
            if call.chunked and call.body is not None:
                body = _chunks_of(call.body)
            connection.request(
                call.method,
                call.path,
                body=body,
                headers=_raw_headers(call),
                encode_chunked=call.chunked,
            )
            response = connection.getresponse()
            return _reply(response.status, response.headers, response.read())
        finally:
            connection.close()

    def send(self, call: Call) -> Reply:
        request = urllib.request.Request(
            self._url(call),
            data=_encoded_body(call.body),
            method=call.method,
            headers=_request_headers(call),
        )
        try:
            with urllib.request.urlopen(
                request, timeout=REQUEST_TIMEOUT_SECONDS
            ) as response:
                return _reply(response.status, response.headers, response.read())
        except urllib.error.HTTPError as error:
            return _reply(error.code, error.headers, error.read())

    def _url(self, call: Call) -> str:
        base = urlsplit(self._base_url)
        return urlunsplit(
            (base.scheme, base.netloc, call.path, urlencode(call.query), "")
        )


def _encoded_body(body: object) -> bytes | None:
    if body is None:
        return None
    return json.dumps(body).encode("utf-8")


def _chunks_of(body: bytes) -> list[bytes]:
    return [
        body[start : start + CHUNK_BYTES] for start in range(0, len(body), CHUNK_BYTES)
    ]


def _raw_headers(call: RawCall) -> dict[str, str]:
    headers = dict(call.headers)
    if call.body is not None:
        headers.setdefault("Content-Type", JSON_CONTENT_TYPE)
    if call.chunked:
        headers["Transfer-Encoding"] = "chunked"
    if call.token is not None:
        headers[AUTHORIZATION_HEADER] = BEARER_PREFIX + call.token
    return headers


def _request_headers(call: Call) -> dict[str, str]:
    headers = dict(call.headers)
    if call.body is not None:
        headers["Content-Type"] = JSON_CONTENT_TYPE
    if call.token is not None:
        headers[AUTHORIZATION_HEADER] = BEARER_PREFIX + call.token
    return headers


def _reply(status: int, headers: Any, raw: bytes) -> Reply:
    decoded = json.loads(raw) if raw else None
    lowered = {name.lower(): value for name, value in headers.items()}
    return Reply(status=status, headers=lowered, json=decoded)
