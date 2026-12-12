from argon2 import PasswordHasher


class Argon2Credentials:
    def __init__(self):
        self.hasher = PasswordHasher()

    def hash(self, password: str) -> str:
        return self.hasher.hash(password)
