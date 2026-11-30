from dataclasses import dataclass

from tests.accounts.accounts_calls import (
    list_tickets_with_authorization,
    parse_timestamp,
)
from tests.support.accounts import sign_in, sign_up
from tests.support.case import ServiceTestCase
from tests.support.client import Reply

EMAIL = "token.refused@ticket-test.org"
PASSWORD = "correct-horse-battery"
UNKNOWN_TOKEN = "unknown-token-value"
REJECTED_STATUS = 401
WWW_AUTHENTICATE_HEADER = "www-authenticate"
BEARER_CHALLENGE = "Bearer"


@dataclass(frozen=True)
class RefusedHeaderRow:
    name: str
    authorization: str | None
    code: str


class BearerTokenNegativeTest(ServiceTestCase):
    def test_missing_or_malformed_authorization_is_refused(self) -> None:
        sign_up(self.client, {"email": EMAIL, "password": PASSWORD})
        issued = sign_in(self.client, EMAIL, PASSWORD).json
        rows = (
            RefusedHeaderRow("no Authorization header", None, "authorization_required"),
            RefusedHeaderRow(
                "Basic scheme", f"Basic {issued['token']}", "authorization_invalid"
            ),
            RefusedHeaderRow(
                "Bearer with nothing after it", "Bearer ", "authorization_invalid"
            ),
            RefusedHeaderRow(
                "Bearer with an unknown token",
                f"Bearer {UNKNOWN_TOKEN}",
                "authorization_invalid",
            ),
        )

        for row in rows:
            with self.subTest(case=row.name):
                reply = list_tickets_with_authorization(self.client, row.authorization)

                self.assertEqual(reply.status, REJECTED_STATUS)
                self.assertEqual(reply.json["code"], row.code)
                self.assertEqual(_challenge(reply), BEARER_CHALLENGE)

    def test_token_is_refused_at_exactly_its_expiry(self) -> None:
        sign_up(self.client, {"email": EMAIL, "password": PASSWORD})
        issued = sign_in(self.client, EMAIL, PASSWORD).json
        self.clock.set_to(parse_timestamp(issued["expires_at"]))

        reply = list_tickets_with_authorization(
            self.client, f"Bearer {issued['token']}"
        )

        self.assertEqual(reply.status, REJECTED_STATUS)
        self.assertEqual(reply.json["code"], "authorization_invalid")
        self.assertEqual(_challenge(reply), BEARER_CHALLENGE)


def _challenge(reply: Reply) -> str:
    return reply.headers[WWW_AUTHENTICATE_HEADER]
