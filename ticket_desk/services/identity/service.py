from uuid import uuid4

from ticket_desk.infrastructure.credentials.argon2_credentials import Argon2Credentials
from ticket_desk.repositories.identity.identity_repository import IdentityRepository
from ticket_desk.services.identity.models import AgentAccount


class IdentityService:
    def __init__(self, repository: IdentityRepository, credentials: Argon2Credentials):
        self.repository = repository
        self.credentials = credentials

    def provision_agent(self, email: str, password: str, now: int) -> AgentAccount:
        connection = self.repository.database.connect()
        try:
            row = connection.execute("SELECT password_hash FROM accounts WHERE role='agent'").fetchone()
        finally:
            connection.close()
        password_hash = self.credentials.hash(password)
        if row is not None and self.credentials.verify(row[0], password):
            password_hash = row[0]
        return self.repository.provision_agent(email, password_hash, str(uuid4()), now)
