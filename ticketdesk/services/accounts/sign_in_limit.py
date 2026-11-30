import threading
from collections.abc import Sequence
from dataclasses import dataclass, field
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


def occupied_places(
    failure_times: Sequence[datetime], running_attempts: int, now: datetime
) -> int:
    return len(recent_failures(failure_times, now)) + running_attempts


@dataclass
class _Standing:
    failures: list[datetime] = field(default_factory=list)
    running_attempts: int = 0


class SignInFailures:
    def __init__(self) -> None:
        self._lock = threading.Lock()
        self._standings: dict[str, _Standing] = {}

    def reserve_attempt(self, key: str, now: datetime) -> None:
        with self._lock:
            self._drop_expired(now)
            standing = self._standings.setdefault(key, _Standing())
            if (
                occupied_places(standing.failures, standing.running_attempts, now)
                >= MAX_FAILED_SIGN_INS
            ):
                raise SignInRateLimited()
            standing.running_attempts += 1

    def record_failure(self, key: str, now: datetime) -> None:
        with self._lock:
            self._drop_expired(now)
            standing = self._standings[key]
            standing.running_attempts -= 1
            standing.failures.append(now)

    def clear(self, key: str) -> None:
        with self._lock:
            standing = self._standings[key]
            standing.running_attempts -= 1
            standing.failures = []
            self._forget_if_idle(key)

    def release_attempt(self, key: str) -> None:
        with self._lock:
            self._standings[key].running_attempts -= 1
            self._forget_if_idle(key)

    def _drop_expired(self, now: datetime) -> None:
        for key, standing in list(self._standings.items()):
            standing.failures = recent_failures(standing.failures, now)
            self._forget_if_idle(key)

    def _forget_if_idle(self, key: str) -> None:
        standing = self._standings[key]
        if not standing.failures and standing.running_attempts == 0:
            del self._standings[key]
