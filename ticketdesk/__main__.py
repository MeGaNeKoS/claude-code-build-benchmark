import logging
import sys

import uvicorn
from fastapi import FastAPI

from ticketdesk.composition import StartupError, build_app
from ticketdesk.infrastructure.config.settings import Config, ConfigError, load_config
from ticketdesk.pkg.clock.clock import SystemClock
from ticketdesk.pkg.logging.json_lines import configure_logging

EXIT_CONFIG_ERROR = 2
EXIT_STARTUP_ERROR = 1
GRACEFUL_SHUTDOWN_SECONDS = 10

logger = logging.getLogger(__name__)


def main() -> int:
    try:
        config = load_config()
    except ConfigError as error:
        return report_config_error(error)
    configure_logging(config.log_level)
    try:
        app = build_app(config, SystemClock())
    except StartupError as error:
        return report_startup_error(error)
    serve(app, config)
    return 0


def report_config_error(error: ConfigError) -> int:
    for problem in error.problems:
        print(f"ticketdesk: configuration error: {problem.variable_name}: {problem.reason}", file=sys.stderr)
    return EXIT_CONFIG_ERROR


def report_startup_error(error: StartupError) -> int:
    print(f"ticketdesk: startup failed: {error}", file=sys.stderr)
    logger.error("startup failed", extra={"reason": str(error)})
    return EXIT_STARTUP_ERROR


def serve(app: FastAPI, config: Config) -> None:
    uvicorn.run(
        app,
        host=config.host,
        port=config.port,
        proxy_headers=True,
        forwarded_allow_ips=config.forwarded_allow_ips,
        timeout_graceful_shutdown=GRACEFUL_SHUTDOWN_SECONDS,
        log_config=None,
        access_log=False,
    )


if __name__ == "__main__":
    sys.exit(main())
