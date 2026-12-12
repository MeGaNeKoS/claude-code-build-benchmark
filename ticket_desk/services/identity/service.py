from uuid import uuid4

from ticket_desk.infrastructure.credentials.argon2_credentials import Argon2Credentials
from ticket_desk.repositories.identity.identity_repository import IdentityRepository
from ticket_desk.services.identity.models import AgentAccount


class IdentityService:
    def __init__(self, repository: IdentityRepository, credentials: Argon2Credentials):
        self.repository = repository
        self.credentials = credentials

    def provision_agent(self, email: str, password: str, now: int) -> AgentAccount:
        existing = self.repository.database
        connection = existing.connect()
        try:
            row = connection.execute("SELECT password_hash FROM accounts WHERE role='agent'").fetchone()
        finally:
            connection.close()
        password_hash = row[0] if row is not None else self.credentials.hash(password)
        if row is not None:
            from argon2 import PasswordHasher
            from argon2.exceptions import VerifyMismatchError
            try:
                PasswordHasher().verify(password_hash, password)
            except VerifyMismatchError:
                password_hash = self.credentials.hash(password)
        return self.repository.provision_agent(email, password_hash, str(uuid4()), now)
