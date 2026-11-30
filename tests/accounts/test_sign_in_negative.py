from dataclasses import dataclass
from functools import partial

from tests.accounts.accounts_calls import sign_in, sign_up
from tests.support.case import ServiceTestCase
from tests.support.client import Reply
from tests.support.together import run_together

EMAIL = "signer.negative@ticket-test.org"
OTHER_EMAIL = "other.signer@ticket-test.org"
UNKNOWN_EMAIL = "nobody@ticket-test.org"
PASSWORD = "correct-horse-battery"
WRONG_PASSWORD = "wrong-horse-battery"
NOT_AN_EMAIL = "not-an-email"
REJECTED_STATUS = 401
SIGNED_IN_STATUS = 201
RATE_LIMITED_STATUS = 429
FAILED_SIGN_IN_BOUND = 5
RACE_ATTEMPTS = 10
PER_REQUEST_FIELDS = ("request_id", "instance")


@dataclass(frozen=True)
class RejectedSignInRow:
    name: str
    email: str
    password: str


REJECTED_SIGN_IN_ROWS = (
    RejectedSignInRow(
        name="wrong password for a real account", email=EMAIL, password=WRONG_PASSWORD
    ),
    RejectedSignInRow(name="unknown email", email=UNKNOWN_EMAIL, password=PASSWORD),
    RejectedSignInRow(
        name="text that is not an email", email=NOT_AN_EMAIL, password=PASSWORD
    ),
)


class SignInNegativeTest(ServiceTestCase):
    def test_rejected_sign_ins_answer_the_same_invalid_credentials_problem(
        self,
    ) -> None:
        sign_up(self.client, {"email": EMAIL, "password": PASSWORD})

        bodies = []
        for row in REJECTED_SIGN_IN_ROWS:
            with self.subTest(case=row.name):
                reply = sign_in(self.client, row.email, row.password)

                self.assertEqual(reply.status, REJECTED_STATUS)
                self.assertEqual(reply.json["code"], "invalid_credentials")
                self.assertEqual(reply.headers["www-authenticate"], "Bearer")
                bodies.append(_without_per_request_fields(reply))

        self.assertEqual(bodies[0], bodies[1])
        self.assertEqual(bodies[0], bodies[2])

    def test_sign_in_is_refused_after_five_failures_and_other_emails_are_unaffected(
        self,
    ) -> None:
        sign_up(self.client, {"email": EMAIL, "password": PASSWORD})
        sign_up(self.client, {"email": OTHER_EMAIL, "password": PASSWORD})
        for _ in range(FAILED_SIGN_IN_BOUND):
            self.assertEqual(
                sign_in(self.client, EMAIL, WRONG_PASSWORD).status, REJECTED_STATUS
            )

        locked = sign_in(self.client, EMAIL, PASSWORD)
        locked_again = sign_in(self.client, EMAIL, WRONG_PASSWORD)

        self.assertEqual(locked.status, RATE_LIMITED_STATUS)
        self.assertEqual(locked.json["code"], "rate_limited")
        self.assertEqual(locked_again.status, RATE_LIMITED_STATUS)
        self.assertEqual(
            sign_in(self.client, OTHER_EMAIL, PASSWORD).status, SIGNED_IN_STATUS
        )

    def test_concurrent_wrong_passwords_are_bounded_at_five(self) -> None:
        sign_up(self.client, {"email": EMAIL, "password": PASSWORD})
        attempts = [
            partial(sign_in, self.client, EMAIL, WRONG_PASSWORD)
            for _ in range(RACE_ATTEMPTS)
        ]

        replies = run_together(attempts)

        rejected = [reply for reply in replies if reply.status == REJECTED_STATUS]
        limited = [reply for reply in replies if reply.status == RATE_LIMITED_STATUS]
        self.assertLessEqual(len(rejected), FAILED_SIGN_IN_BOUND)
        self.assertEqual(len(rejected) + len(limited), RACE_ATTEMPTS)
        for reply in rejected:
            self.assertEqual(reply.json["code"], "invalid_credentials")
        for reply in limited:
            self.assertEqual(reply.json["code"], "rate_limited")
        self.assertEqual(
            sign_in(self.client, EMAIL, PASSWORD).status, RATE_LIMITED_STATUS
        )


def _without_per_request_fields(reply: Reply) -> dict[str, object]:
    return {
        key: value for key, value in reply.json.items() if key not in PER_REQUEST_FIELDS
    }
