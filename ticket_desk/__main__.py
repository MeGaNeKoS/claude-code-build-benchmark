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
    except ValueError as error:
        print(str(error), file=sys.stderr)
        raise SystemExit(2) from error
    uvicorn.run(create_app(), host=settings.host, port=settings.port, log_config=None, timeout_graceful_shutdown=10)


if __name__ == "__main__":
    main()
