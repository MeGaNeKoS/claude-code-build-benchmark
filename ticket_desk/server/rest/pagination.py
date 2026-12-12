import base64
import json
from dataclasses import dataclass
from uuid import UUID


@dataclass(frozen=True)
class Cursor:
    timestamp: int
    identifier: str


def encode_cursor(scope: str, timestamp: int, identifier: str) -> str:
    payload = json.dumps({"v": 1, "scope": scope, "time": timestamp, "id": identifier}, separators=(",", ":")).encode("utf-8")
    return base64.urlsafe_b64encode(payload).decode("ascii").rstrip("=")


def decode_cursor(value: str, expected_scope: str) -> Cursor:
    if not value or len(value) > 1024:
        raise ValueError("invalid cursor")
    try:
        payload = base64.b64decode(value + "=" * (-len(value) % 4), altchars=b"-_", validate=True)
        decoded = json.loads(payload)
        if set(decoded) != {"v", "scope", "time", "id"} or decoded["v"] != 1 or decoded["scope"] != expected_scope:
            raise ValueError("invalid cursor")
        if isinstance(decoded["time"], bool) or not isinstance(decoded["time"], int):
            raise ValueError("invalid cursor")
        identifier = str(UUID(decoded["id"]))
        if identifier != decoded["id"]:
            raise ValueError("invalid cursor")
        return Cursor(decoded["time"], identifier)
    except (ValueError, TypeError, KeyError, json.JSONDecodeError) as error:
        raise ValueError("invalid cursor") from error
