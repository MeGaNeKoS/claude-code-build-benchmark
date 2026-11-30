from datetime import datetime

from tests.accounts.accounts_calls import sign_in, sign_up
from tests.support.case import ServiceTestCase

MIXED_CASE_EMAIL = "Mixed.Case@Ticket-Test.org"
LOWERCASE_EMAIL = "mixed.case@ticket-test.org"
PASSWORD = "correct-horse-battery"
LENGTH_ROWS = (12, 128)


class SignUpPositiveTest(ServiceTestCase):
    def test_sign_up_creates_a_customer_account_that_can_sign_in(self) -> None:
        reply = sign_up(self.client, {"email": MIXED_CASE_EMAIL, "password": PASSWORD})

        self.assertEqual(reply.status, 201)
        self.assertIsInstance(reply.json["id"], int)
        self.assertNotIsInstance(reply.json["id"], bool)
        self.assertEqual(reply.json["email"], LOWERCASE_EMAIL)
        self.assertEqual(reply.json["role"], "customer")
        self.assertEqual(_parsed(reply.json["created_at"]), self.clock.now())
        self.assertRegex(
            reply.json["created_at"], r"^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z$"
        )

        signed_in = sign_in(self.client, MIXED_CASE_EMAIL, PASSWORD)
        self.assertEqual(signed_in.status, 201)

    def test_passwords_at_the_length_limits_sign_up_and_sign_in(self) -> None:
        for length in LENGTH_ROWS:
            with self.subTest(password_length=length):
                email = f"length-{length}@ticket-test.org"
                password = "p" * length

                signed_up = sign_up(self.client, {"email": email, "password": password})
                signed_in = sign_in(self.client, email, password)

                self.assertEqual(signed_up.status, 201)
                self.assertEqual(signed_in.status, 201)


def _parsed(created_at: str) -> datetime:
    return datetime.fromisoformat(created_at)
