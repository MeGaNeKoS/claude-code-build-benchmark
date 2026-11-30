import socket
import threading
import time
from collections.abc import Iterator
from contextlib import contextmanager
from datetime import timedelta
from pathlib import Path
from tempfile import TemporaryDirectory

import uvicorn

from tests.support.client import Client
from ticketdesk.composition import build_app
from ticketdesk.infrastructure.config.settings import Config
from ticketdesk.pkg.clock.clock import Clock

LOOPBACK_HOST = "127.0.0.1"
DATABASE_FILE_NAME = "ticketdesk.db"
AGENT_EMAIL = "agent@ticket-test.org"
AGENT_PASSWORD = "agent-password-123"
STARTUP_LIMIT = timedelta(seconds=10)
SHUTDOWN_LIMIT = timedelta(seconds=10)
POLL_INTERVAL_SECONDS = 0.01


@contextmanager
def running_service(
    clock: Clock,
    database_path: Path | None = None,
    agent_password: str = AGENT_PASSWORD,
) -> Iterator[Client]:
    with _database_file(database_path) as path, _loopback_socket() as listener:
        config = Config(
            database_path=path,
            agent_email=AGENT_EMAIL,
            agent_password=agent_password,
        )
        server = uvicorn.Server(
            uvicorn.Config(
                build_app(config, clock),
                log_config=None,
                access_log=False,
            )
        )
        serving = threading.Thread(
            target=server.run, kwargs={"sockets": [listener]}, daemon=True
        )
        serving.start()
        try:
            _wait_until_started(server, serving)
            port = listener.getsockname()[1]
            yield Client(f"http://{LOOPBACK_HOST}:{port}", path)
        finally:
            _stop(server, serving)


@contextmanager
def _database_file(database_path: Path | None) -> Iterator[Path]:
    if database_path is not None:
        yield database_path
        return
    with TemporaryDirectory() as folder:
        yield Path(folder) / DATABASE_FILE_NAME


@contextmanager
def _loopback_socket() -> Iterator[socket.socket]:
    listener = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
    try:
        listener.bind((LOOPBACK_HOST, 0))
        listener.listen()
        yield listener
    finally:
        listener.close()


def _wait_until_started(server: uvicorn.Server, serving: threading.Thread) -> None:
    deadline = time.monotonic() + STARTUP_LIMIT.total_seconds()
    while not server.started:
        if not serving.is_alive():
            raise RuntimeError("service stopped before it started")
        if time.monotonic() > deadline:
            raise TimeoutError(f"service did not start within {STARTUP_LIMIT}")
        time.sleep(POLL_INTERVAL_SECONDS)


def _stop(server: uvicorn.Server, serving: threading.Thread) -> None:
    server.should_exit = True
    serving.join(SHUTDOWN_LIMIT.total_seconds())
    if serving.is_alive():
        raise TimeoutError(f"service did not stop within {SHUTDOWN_LIMIT}")
