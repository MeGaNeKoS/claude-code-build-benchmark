from datetime import datetime
from typing import Protocol

from ticketdesk.services.accounts.accounts import (
    EmailAddress,
    NewSession,
    NewUser,
    Password,
    PasswordHash,
    StoredCredentials,
    User,
)


class UserStore(Protocol):
    def add_user(self, new_user: NewUser) -> User: ...

    def find_credentials(self, email: EmailAddress) -> StoredCredentials | None: ...


class SessionStore(Protocol):
    def start_session(self, session: NewSession, now: datetime) -> None: ...


class PasswordHasher(Protocol):
    def hash(self, password: Password) -> PasswordHash: ...

    def verify(self, password_text: str, stored: PasswordHash | None) -> bool: ...
