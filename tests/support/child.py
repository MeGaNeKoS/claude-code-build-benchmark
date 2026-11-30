import os
import socket
import subprocess
import sys
from collections.abc import Mapping
from dataclasses import dataclass
from datetime import timedelta
from pathlib import Path

from tests.support.service import LOOPBACK_HOST

REPOSITORY_ROOT = Path(__file__).resolve().parents[2]
ENTRY_MODULE = "ticketdesk"
SETTING_PREFIX = "TICKETDESK_"
CHILD_LIMIT = timedelta(seconds=30)


@dataclass(frozen=True)
class ChildRun:
    exit_code: int
    stdout: str
    stderr: str


def run_entry(settings: Mapping[str, str]) -> ChildRun:
    completed = subprocess.run(
        [sys.executable, "-m", ENTRY_MODULE],
        cwd=REPOSITORY_ROOT,
        env=_child_environment(settings),
        capture_output=True,
        text=True,
        timeout=CHILD_LIMIT.total_seconds(),
        check=False,
    )
    return ChildRun(
        exit_code=completed.returncode,
        stdout=completed.stdout,
        stderr=completed.stderr,
    )


def free_loopback_port() -> int:
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as probe:
        probe.bind((LOOPBACK_HOST, 0))
        return probe.getsockname()[1]


def _child_environment(settings: Mapping[str, str]) -> dict[str, str]:
    inherited = {
        name: value
        for name, value in os.environ.items()
        if not name.startswith(SETTING_PREFIX)
    }
    return inherited | dict(settings)
