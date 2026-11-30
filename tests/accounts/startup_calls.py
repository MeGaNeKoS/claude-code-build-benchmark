from collections.abc import Mapping
from pathlib import Path

from tests.support.child import free_loopback_port
from tests.support.service import AGENT_EMAIL, AGENT_PASSWORD

DATABASE_PATH_SETTING = "TICKETDESK_DATABASE_PATH"
AGENT_EMAIL_SETTING = "TICKETDESK_AGENT_EMAIL"
AGENT_PASSWORD_SETTING = "TICKETDESK_AGENT_PASSWORD"
PORT_SETTING = "TICKETDESK_PORT"


def startup_settings(
    database_path: Path, changes: Mapping[str, str | None] | None = None
) -> dict[str, str]:
    settings = {
        DATABASE_PATH_SETTING: str(database_path),
        AGENT_EMAIL_SETTING: AGENT_EMAIL,
        AGENT_PASSWORD_SETTING: AGENT_PASSWORD,
        PORT_SETTING: str(free_loopback_port()),
    }
    for name, value in (changes or {}).items():
        if value is None:
            settings.pop(name)
        else:
            settings[name] = value
    return settings
