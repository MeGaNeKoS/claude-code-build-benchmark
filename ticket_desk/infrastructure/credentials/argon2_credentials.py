import hashlib
import secrets
from uuid import uuid4
from argon2 import PasswordHasher
from argon2.exceptions import VerifyMismatchError


class Argon2Credentials:
    def __init__(self):
        self.hasher = PasswordHasher(memory_cost=65536, time_cost=3, parallelism=1)

    def hash(self, password: str) -> str:
        return self.hasher.hash(password)

    def verify(self, password_hash: str, password: str) -> bool:
        try:
            self.hasher.verify(password_hash, password)
        except VerifyMismatchError:
            return False
        return True

    def new_token(self) -> str:
        return secrets.token_urlsafe(32)

    def new_id(self) -> str:
        return str(uuid4())

    def digest(self, token: str) -> str:
        return hashlib.sha256(token.encode("ascii")).hexdigest()
