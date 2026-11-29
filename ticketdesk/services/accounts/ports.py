from typing import Protocol

from ticketdesk.services.accounts.accounts import NewUser, Password, PasswordHash, User


class UserStore(Protocol):
    def add_user(self, new_user: NewUser) -> User: ...


class PasswordHasher(Protocol):
    def hash(self, password: Password) -> PasswordHash: ...
