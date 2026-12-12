from dataclasses import dataclass


@dataclass(frozen=True)
class AgentAccount:
    id: str
    email: str
    password_hash: str
    created_at: int


@dataclass(frozen=True)
class AccountCredentials:
    id: str
    email: str
    role: str
    password_hash: str


@dataclass(frozen=True)
class Actor:
    id: str
    role: str
