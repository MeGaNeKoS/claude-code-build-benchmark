from ticketdesk.pkg.clock.clock import Clock
from ticketdesk.services.accounts.accounts import (
    EmailAddress,
    NewUser,
    Password,
    Role,
    User,
)
from ticketdesk.services.accounts.ports import PasswordHasher, UserStore


class AccountService:
    def __init__(self, users: UserStore, hasher: PasswordHasher, clock: Clock) -> None:
        self._users = users
        self._hasher = hasher
        self._clock = clock

    def sign_up(self, email: EmailAddress, password: Password) -> User:
        password_hash = self._hasher.hash(password)
        return self._users.add_user(
            NewUser(
                email=email,
                password_hash=password_hash,
                role=Role.CUSTOMER,
                created_at=self._clock.now(),
            )
        )
