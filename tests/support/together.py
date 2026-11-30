import threading
from collections.abc import Callable, Sequence
from concurrent.futures import ThreadPoolExecutor, wait
from datetime import timedelta
from typing import TypeVar

START_LIMIT = timedelta(seconds=10)
FINISH_LIMIT = timedelta(seconds=60)

Result = TypeVar("Result")


def run_together(actions: Sequence[Callable[[], Result]]) -> list[Result]:
    start = threading.Barrier(len(actions), timeout=START_LIMIT.total_seconds())
    with ThreadPoolExecutor(max_workers=len(actions)) as pool:
        futures = [pool.submit(_after_barrier, start, action) for action in actions]
        _, unfinished = wait(futures, timeout=FINISH_LIMIT.total_seconds())
        if unfinished:
            raise TimeoutError(
                f"{len(unfinished)} of {len(actions)} actions did not finish within {FINISH_LIMIT}"
            )
        return [future.result() for future in futures]


def _after_barrier(start: threading.Barrier, action: Callable[[], Result]) -> Result:
    start.wait()
    return action()
