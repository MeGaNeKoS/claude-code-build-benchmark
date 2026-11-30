from dataclasses import dataclass
from functools import partial

from tests.accounts.accounts_calls import sign_in, sign_up
from tests.support.case import ServiceTestCase
from tests.support.client import Reply
from tests.support.together import run_together

PASSWORD = "correct-horse-battery"
FIRST_PASSWORD = "first-password-123"
SECOND_PASSWORD = "second-password-456"
RACE_ROUNDS = 10
SIGNED_UP_STATUS = 201
EMAIL_TAKEN_STATUS = 409
INVALID_CREDENTIALS_STATUS = 401


@dataclass(frozen=True)
class InvalidSignUpRow:
    name: str
    body: dict[str, object]
    offending_field: str
    usable_email: str | None


INVALID_SIGN_UP_ROWS = (
    InvalidSignUpRow(
        name="email is not an address",
        body={"email": "not-an-address", "password": PASSWORD},
        offending_field="body.email",
        usable_email=None,
    ),
    InvalidSignUpRow(
        name="password of 11 characters",
        body={"email": "short-password@ticket-test.org", "password": "p" * 11},
        offending_field="body.password",
        usable_email="short-password@ticket-test.org",
    ),
    InvalidSignUpRow(
        name="password of 129 characters",
        body={"email": "long-password@ticket-test.org", "password": "p" * 129},
        offending_field="body.password",
        usable_email="long-password@ticket-test.org",
    ),
    InvalidSignUpRow(
        name="email missing",
        body={"password": PASSWORD},
        offending_field="body.email",
        usable_email=None,
    ),
    InvalidSignUpRow(
        name="password missing",
        body={"email": "missing-password@ticket-test.org"},
        offending_field="body.password",
        usable_email="missing-password@ticket-test.org",
    ),
    InvalidSignUpRow(
        name="email as a number",
        body={"email": 12345, "password": PASSWORD},
        offending_field="body.email",
        usable_email=None,
    ),
)


class SignUpNegativeTest(ServiceTestCase):
    def test_invalid_sign_up_is_refused_and_creates_no_account(self) -> None:
        for row in INVALID_SIGN_UP_ROWS:
            with self.subTest(case=row.name):
                reply = sign_up(self.client, row.body)

                self.assertEqual(reply.status, 400)
                self.assertEqual(reply.json["code"], "request_invalid")
                self.assertIn(row.offending_field, _error_fields(reply))
                if row.usable_email is not None:
                    later = sign_up(
                        self.client, {"email": row.usable_email, "password": PASSWORD}
                    )
                    self.assertEqual(later.status, SIGNED_UP_STATUS)

    def test_email_already_taken_in_any_letter_case_is_refused(self) -> None:
        first = sign_up(
            self.client, {"email": "Owner@Ticket-Test.org", "password": FIRST_PASSWORD}
        )
        second = sign_up(
            self.client, {"email": "OWNER@ticket-test.ORG", "password": SECOND_PASSWORD}
        )

        self.assertEqual(first.status, SIGNED_UP_STATUS)
        self.assertEqual(second.status, EMAIL_TAKEN_STATUS)
        self.assertEqual(second.json["code"], "email_taken")
        self.assertEqual(
            sign_in(self.client, "owner@ticket-test.org", FIRST_PASSWORD).status, 201
        )
        refused = sign_in(self.client, "owner@ticket-test.org", SECOND_PASSWORD)
        self.assertEqual(refused.status, INVALID_CREDENTIALS_STATUS)
        self.assertEqual(refused.json["code"], "invalid_credentials")

    def test_two_sign_ups_for_one_email_at_once_give_one_account(self) -> None:
        for round_number in range(RACE_ROUNDS):
            with self.subTest(round=round_number):
                email = f"race-{round_number}@ticket-test.org"
                attempts = [
                    partial(
                        sign_up, self.client, {"email": email, "password": password}
                    )
                    for password in (FIRST_PASSWORD, SECOND_PASSWORD)
                ]

                statuses = sorted(reply.status for reply in run_together(attempts))
                self.assertEqual(statuses, [SIGNED_UP_STATUS, EMAIL_TAKEN_STATUS])

                signed_in = sorted(
                    sign_in(self.client, email, password).status
                    for password in (FIRST_PASSWORD, SECOND_PASSWORD)
                )
                self.assertEqual(
                    signed_in, [SIGNED_UP_STATUS, INVALID_CREDENTIALS_STATUS]
                )


def _error_fields(reply: Reply) -> list[str]:
    return [error["field"] for error in reply.json["errors"]]
