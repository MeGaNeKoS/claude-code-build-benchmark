from collections.abc import Callable

from ticketdesk.pkg.clock.clock import Clock
from ticketdesk.services.accounts.accounts import (
    Actor,
    AgentSeedingAction,
    CreateAgent,
    EmailAddress,
    IssuedSession,
    NewUser,
    Password,
    PasswordHash,
    ResetAgentPassword,
    Role,
    SessionToken,
    StoredCredentials,
    User,
    agent_seeding_action,
    new_session,
    parse_email,
    session_expiry,
    session_is_active,
    sign_in_attempt_key,
    token_digest,
)
from ticketdesk.services.accounts.errors import (
    InvalidCredentials,
    InvalidEmail,
    InvalidSessionToken,
)
from ticketdesk.services.accounts.ports import PasswordHasher, SessionStore, UserStore
from ticketdesk.services.accounts.sign_in_limit import SignInFailures


class AccountService:
    def __init__(
        self,
        users: UserStore,
        sessions: SessionStore,
        hasher: PasswordHasher,
        failures: SignInFailures,
        new_token: Callable[[], SessionToken],
        clock: Clock,
    ) -> None:
        self._users = users
        self._sessions = sessions
        self._hasher = hasher
        self._failures = failures
        self._new_token = new_token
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

    def sign_in(self, email_text: str, password_text: str) -> IssuedSession:
        now = self._clock.now()
        attempt_key = sign_in_attempt_key(email_text)
        self._failures.reserve_attempt(attempt_key, now)
        try:
            credentials = self._matching_credentials(email_text, password_text)
        except BaseException:
            self._failures.release_attempt(attempt_key)
            raise
        if credentials is None:
            self._failures.record_failure(attempt_key, now)
            raise InvalidCredentials()
        self._failures.clear(attempt_key)
        token = self._new_token()
        self._sessions.start_session(new_session(credentials.user_id, token, now), now)
        return IssuedSession(token=token, expires_at=session_expiry(now))

    def authenticate(self, token_text: str) -> Actor:
        now = self._clock.now()
        record = self._sessions.find_session(token_digest(SessionToken(token_text)))
        if record is None or not session_is_active(record.expires_at, now):
            raise InvalidSessionToken()
        return Actor(user_id=record.user_id, role=record.role)

    def ensure_agent(self, email: EmailAddress, password: Password) -> None:
        existing = self._users.find_user(email)
        action = agent_seeding_action(existing)
        password_hash = self._hasher.hash(password)
        self._apply_agent_seeding(action, email, password_hash)

    def _apply_agent_seeding(
        self,
        action: AgentSeedingAction,
        email: EmailAddress,
        password_hash: PasswordHash,
    ) -> None:
        match action:
            case CreateAgent():
                self._users.add_user(
                    NewUser(
                        email=email,
                        password_hash=password_hash,
                        role=Role.AGENT,
                        created_at=self._clock.now(),
                    )
                )
            case ResetAgentPassword(user_id=user_id):
                self._users.set_password_hash(user_id, password_hash)

    def _matching_credentials(
        self, email_text: str, password_text: str
    ) -> StoredCredentials | None:
        credentials = self._find_credentials(email_text)
        stored_hash = credentials.password_hash if credentials is not None else None
        if not self._hasher.verify(password_text, stored_hash):
            return None
        return credentials

    def _find_credentials(self, email_text: str) -> StoredCredentials | None:
        try:
            email = parse_email(email_text)
        except InvalidEmail:
            return None
        return self._users.find_credentials(email)
