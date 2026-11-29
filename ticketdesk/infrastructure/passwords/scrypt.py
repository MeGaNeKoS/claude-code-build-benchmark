import base64
import hashlib
import hmac
import secrets
import threading
from collections.abc import Iterator
from contextlib import contextmanager
from dataclasses import dataclass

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
HASH_PARAMETERS = f"ln={SCRYPT_LOG_N},r={SCRYPT_R},p={SCRYPT_P}"
HASH_SEPARATOR = "$"
HASH_FIELD_COUNT = 5
BASE64_TEXT_ENCODING = "ascii"
PASSWORD_ENCODING = "utf-8"
PASSWORD_ENCODING_ERRORS = "surrogatepass"
UNKNOWN_ACCOUNT_PASSWORD = "placeholder for accounts that do not exist"
UNKNOWN_HASH_FORMAT_MESSAGE = "stored password hash has an unknown format"


@dataclass(frozen=True)
class ParsedPasswordHash:
    salt: bytes
    key: bytes


class ScryptPasswordHasher:
    def __init__(self) -> None:
        self._slots = threading.BoundedSemaphore(MAX_CONCURRENT_HASHES)
        self._unknown_account_hash = new_password_hash(
            Password(UNKNOWN_ACCOUNT_PASSWORD)
        )

    def hash(self, password: Password) -> PasswordHash:
        with self._hash_slot():
            return new_password_hash(password)

    def verify(self, password_text: str, stored: PasswordHash | None) -> bool:
        with self._hash_slot():
            return check_password(
                password_text, self._unknown_account_hash if stored is None else stored
            )

    @contextmanager
    def _hash_slot(self) -> Iterator[None]:
        if not self._slots.acquire(timeout=HASH_WAIT_SECONDS):
            raise PasswordHashingBusy()
        try:
            yield
        finally:
            self._slots.release()


def new_password_hash(password: Password) -> PasswordHash:
    salt = secrets.token_bytes(SALT_BYTES)
    return encode_password_hash(salt, scrypt_key(password.value, salt))


def check_password(password_text: str, stored: PasswordHash) -> bool:
    parsed = parse_password_hash(stored)
    return hmac.compare_digest(scrypt_key(password_text, parsed.salt), parsed.key)


def scrypt_key(password_text: str, salt: bytes) -> bytes:
    return hashlib.scrypt(
        password_text.encode(PASSWORD_ENCODING, PASSWORD_ENCODING_ERRORS),
        salt=salt,
        n=SCRYPT_N,
        r=SCRYPT_R,
        p=SCRYPT_P,
        dklen=KEY_BYTES,
        maxmem=SCRYPT_MAX_MEMORY_BYTES,
    )


def encode_password_hash(salt: bytes, key: bytes) -> PasswordHash:
    fields = ["", HASH_SCHEME, HASH_PARAMETERS, encode_base64(salt), encode_base64(key)]
    return PasswordHash(HASH_SEPARATOR.join(fields))


def parse_password_hash(stored: PasswordHash) -> ParsedPasswordHash:
    fields = stored.split(HASH_SEPARATOR)
    if (
        len(fields) != HASH_FIELD_COUNT
        or fields[0]
        or fields[1] != HASH_SCHEME
        or fields[2] != HASH_PARAMETERS
    ):
        raise ValueError(UNKNOWN_HASH_FORMAT_MESSAGE)
    _, _, _, salt_text, key_text = fields
    return ParsedPasswordHash(
        salt=decode_base64(salt_text), key=decode_base64(key_text)
    )


def encode_base64(value: bytes) -> str:
    return base64.b64encode(value).decode(BASE64_TEXT_ENCODING)


def decode_base64(text: str) -> bytes:
    return base64.b64decode(text)
