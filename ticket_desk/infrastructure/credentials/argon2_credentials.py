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
