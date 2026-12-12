from dataclasses import dataclass


@dataclass(frozen=True)
class AgentAccount:
    id: str
    email: str
    password_hash: str
    created_at: int
