from datetime import datetime
from typing import Protocol

from ticketdesk.services.accounts.accounts import (
    EmailAddress,
    NewSession,
    NewUser,
    Password,
    PasswordHash,
    SessionRecord,
    StoredCredentials,
    TokenDigest,
    User,
    UserId,
)


class UserStore(Protocol):
    def add_user(self, new_user: NewUser) -> User: ...

    def find_credentials(self, email: EmailAddress) -> StoredCredentials | None: ...

    def find_user(self, email: EmailAddress) -> User | None: ...

    def set_password_hash(
        self, user_id: UserId, password_hash: PasswordHash
    ) -> None: ...


class SessionStore(Protocol):
    def start_session(self, session: NewSession, now: datetime) -> None: ...

    def find_session(self, digest: TokenDigest) -> SessionRecord | None: ...


class PasswordHasher(Protocol):
    def hash(self, password: Password) -> PasswordHash: ...

    def verify(self, password_text: str, stored: PasswordHash | None) -> bool: ...
