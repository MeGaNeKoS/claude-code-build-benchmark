from dataclasses import dataclass
import ipaddress
import os


@dataclass(frozen=True)
class Settings:
    host: str
    port: int
    agent_email: str
    agent_password: str
    database_path: str
    trusted_proxy_ip: str | None


def load_settings() -> Settings:
    agent_email = os.environ.get("TICKET_DESK_AGENT_EMAIL", "").strip()
    agent_password = os.environ.get("TICKET_DESK_AGENT_PASSWORD", "")
    if not agent_email:
        raise ValueError("TICKET_DESK_AGENT_EMAIL is required")
    if not agent_password:
        raise ValueError("TICKET_DESK_AGENT_PASSWORD is required")
    port_text = os.environ.get("TICKET_DESK_PORT", "8000")
    try:
        port = int(port_text)
    except ValueError as error:
        raise ValueError("TICKET_DESK_PORT must be an integer") from error
    if not 1 <= port <= 65535:
        raise ValueError("TICKET_DESK_PORT must be between 1 and 65535")
    proxy = os.environ.get("TICKET_DESK_TRUSTED_PROXY_IP")
    if proxy:
        ipaddress.ip_address(proxy)
    return Settings(os.environ.get("TICKET_DESK_HOST", "127.0.0.1"), port, agent_email, agent_password, os.environ.get("TICKET_DESK_DB_PATH", "ticket-desk.sqlite3"), proxy)
