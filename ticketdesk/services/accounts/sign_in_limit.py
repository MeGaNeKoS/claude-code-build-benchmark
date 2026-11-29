import threading
from collections.abc import Sequence
from datetime import datetime, timedelta

from ticketdesk.services.accounts.errors import SignInRateLimited

MAX_FAILED_SIGN_INS = 5
FAILED_SIGN_IN_WINDOW = timedelta(minutes=15)


def recent_failures(failure_times: Sequence[datetime], now: datetime) -> list[datetime]:
    return [
        failed_at
        for failed_at in failure_times
        if now - failed_at < FAILED_SIGN_IN_WINDOW
    ]


def is_locked(failure_times: Sequence[datetime], now: datetime) -> bool:
    return len(recent_failures(failure_times, now)) >= MAX_FAILED_SIGN_INS


class SignInFailures:
    def __init__(self) -> None:
        self._lock = threading.Lock()
        self._failures: dict[str, list[datetime]] = {}

    def ensure_allowed(self, key: str, now: datetime) -> None:
        with self._lock:
            self._drop_expired(now)
            if is_locked(self._failures.get(key, []), now):
                raise SignInRateLimited()

    def record_failure(self, key: str, now: datetime) -> None:
        with self._lock:
            self._drop_expired(now)
            self._failures[key] = [*self._failures.get(key, []), now]

    def clear(self, key: str) -> None:
        with self._lock:
            self._failures.pop(key, None)

    def _drop_expired(self, now: datetime) -> None:
        for key in list(self._failures):
            remaining = recent_failures(self._failures[key], now)
            if remaining:
                self._failures[key] = remaining
            else:
                del self._failures[key]
