import base64
import hashlib
import secrets
import threading

from ticketdesk.services.accounts.accounts import Password, PasswordHash
from ticketdesk.services.accounts.errors import PasswordHashingBusy

MAX_CONCURRENT_HASHES = 4
HASH_WAIT_SECONDS = 10
SCRYPT_LOG_N = 15
SCRYPT_N = 2**SCRYPT_LOG_N
SCRYPT_R = 8
SCRYPT_P = 1
SCRYPT_MAX_MEMORY_BYTES = 64 * 1024 * 1024
SALT_BYTES = 16
KEY_BYTES = 64
HASH_SCHEME = "scrypt"
PASSWORD_ENCODING = "utf-8"
PASSWORD_ENCODING_ERRORS = "surrogatepass"


class ScryptPasswordHasher:
    def __init__(self) -> None:
        self._slots = threading.BoundedSemaphore(MAX_CONCURRENT_HASHES)

    def hash(self, password: Password) -> PasswordHash:
        if not self._slots.acquire(timeout=HASH_WAIT_SECONDS):
            raise PasswordHashingBusy()
        try:
            return new_password_hash(password)
        finally:
            self._slots.release()


def new_password_hash(password: Password) -> PasswordHash:
    salt = secrets.token_bytes(SALT_BYTES)
    key = hashlib.scrypt(
        password.value.encode(PASSWORD_ENCODING, PASSWORD_ENCODING_ERRORS),
        salt=salt,
        n=SCRYPT_N,
        r=SCRYPT_R,
        p=SCRYPT_P,
        dklen=KEY_BYTES,
        maxmem=SCRYPT_MAX_MEMORY_BYTES,
    )
    return PasswordHash(
        f"${HASH_SCHEME}$ln={SCRYPT_LOG_N},r={SCRYPT_R},p={SCRYPT_P}"
        f"${base64.b64encode(salt).decode('ascii')}"
        f"${base64.b64encode(key).decode('ascii')}"
    )
