from dataclasses import dataclass
from pathlib import Path
from typing import Literal

from pydantic import Field, ValidationError
from pydantic_settings import BaseSettings, SettingsConfigDict

ENVIRONMENT_PREFIX = "TICKETDESK_"
MIN_PORT = 1
MAX_PORT = 65535
DEFAULT_HOST = "127.0.0.1"
DEFAULT_PORT = 8000
DEFAULT_FORWARDED_ALLOW_IPS = "127.0.0.1"

LogLevel = Literal["DEBUG", "INFO", "WARNING", "ERROR"]
DEFAULT_LOG_LEVEL: LogLevel = "INFO"


class Config(BaseSettings):
    model_config = SettingsConfigDict(env_prefix=ENVIRONMENT_PREFIX, frozen=True, extra="ignore")

    database_path: Path
    agent_email: str
    agent_password: str = Field(repr=False)
    host: str = DEFAULT_HOST
    port: int = Field(default=DEFAULT_PORT, ge=MIN_PORT, le=MAX_PORT)
    forwarded_allow_ips: str = DEFAULT_FORWARDED_ALLOW_IPS
    log_level: LogLevel = DEFAULT_LOG_LEVEL


@dataclass(frozen=True)
class ConfigProblem:
    variable_name: str
    reason: str


class ConfigError(Exception):
    def __init__(self, problems: tuple[ConfigProblem, ...]) -> None:
        self.problems = problems
        super().__init__("; ".join(f"{problem.variable_name}: {problem.reason}" for problem in problems))


def load_config() -> Config:
    try:
        return Config()  # type: ignore[call-arg]
    except ValidationError as error:
        raise ConfigError(config_problems(error)) from error


def config_problems(error: ValidationError) -> tuple[ConfigProblem, ...]:
    return tuple(
        ConfigProblem(variable_name=variable_name(detail["loc"]), reason=detail["msg"])
        for detail in error.errors()
    )


def variable_name(location: tuple[int | str, ...]) -> str:
    return f"{ENVIRONMENT_PREFIX}{str(location[0]).upper()}"
