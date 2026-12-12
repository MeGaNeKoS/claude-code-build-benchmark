import logging
import sys

import uvicorn

from ticket_desk.infrastructure.configuration.settings import load_settings
from ticket_desk.infrastructure.logging import configure_logging
from ticket_desk.server.rest.app import create_app


def main() -> None:
    configure_logging()
    try:
        settings = load_settings()
        uvicorn.run(create_app(settings), host=settings.host, port=settings.port, log_config=None, timeout_graceful_shutdown=10, proxy_headers=False)
    except Exception as error:
        logging.getLogger("ticket_desk.startup").error("service_startup_failed", extra={"failure_type": type(error).__name__})
        raise SystemExit(2) from error


if __name__ == "__main__":
    main()

