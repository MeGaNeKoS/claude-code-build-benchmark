from datetime import UTC, datetime, timedelta

STAND_IN_START = datetime(2026, 11, 30, 10, 0, 0, tzinfo=UTC)


class StandInClock:
    def __init__(self, start: datetime = STAND_IN_START) -> None:
        self._now = start

    def now(self) -> datetime:
        return self._now

    def set_to(self, moment: datetime) -> None:
        self._now = moment

    def move_by(self, delta: timedelta) -> None:
        self._now += delta
