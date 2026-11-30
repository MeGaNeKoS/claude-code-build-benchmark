from datetime import timedelta

from tests.accounts.accounts_calls import (
    list_tickets_with_authorization,
    parse_timestamp,
)
from tests.support.accounts import sign_in, sign_up
from tests.support.case import ServiceTestCase

EMAIL = "Signer.In@Ticket-Test.org"
OTHER_CASE_EMAIL = "signer.in@TICKET-test.org"
PASSWORD = "correct-horse-battery"
WRONG_PASSWORD = "wrong-horse-battery"
SIGNED_IN_STATUS = 201
REJECTED_STATUS = 401
FAILURES_BEFORE_SUCCESS = 4
FAILURE_WINDOW = timedelta(minutes=15)
FAILED_SIGN_IN_BOUND = 5
TOKEN_LIFETIME = timedelta(hours=24)


class SignInPositiveTest(ServiceTestCase):
    def test_sign_in_with_another_letter_case_issues_a_token_that_lists_tickets(
        self,
    ) -> None:
        sign_up(self.client, {"email": EMAIL, "password": PASSWORD})

        reply = sign_in(self.client, OTHER_CASE_EMAIL, PASSWORD)

        self.assertEqual(reply.status, SIGNED_IN_STATUS)
        self.assertTrue(reply.json["token"])
        self.assertEqual(reply.json["token_type"], "Bearer")
        self.assertEqual(
            parse_timestamp(reply.json["expires_at"]),
            self.clock.now() + TOKEN_LIFETIME,
        )
        self.assertRegex(
            reply.json["expires_at"], r"^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z$"
        )

        listed = list_tickets_with_authorization(
            self.client, f"Bearer {reply.json['token']}"
        )
        self.assertEqual(listed.status, 200)

    def test_right_password_after_four_failures_clears_the_count(self) -> None:
        sign_up(self.client, {"email": EMAIL, "password": PASSWORD})

        first_batch = [
            sign_in(self.client, EMAIL, WRONG_PASSWORD)
            for _ in range(FAILURES_BEFORE_SUCCESS)
        ]
        self.assertEqual(
            [reply.status for reply in first_batch],
            [REJECTED_STATUS] * FAILURES_BEFORE_SUCCESS,
        )
        self.assertEqual(sign_in(self.client, EMAIL, PASSWORD).status, SIGNED_IN_STATUS)

        second_batch = [
            sign_in(self.client, EMAIL, WRONG_PASSWORD)
            for _ in range(FAILURES_BEFORE_SUCCESS)
        ]
        self.assertEqual(
            [reply.status for reply in second_batch],
            [REJECTED_STATUS] * FAILURES_BEFORE_SUCCESS,
        )
        self.assertEqual(sign_in(self.client, EMAIL, PASSWORD).status, SIGNED_IN_STATUS)

    def test_sign_in_succeeds_once_the_failures_are_fifteen_minutes_old(self) -> None:
        sign_up(self.client, {"email": EMAIL, "password": PASSWORD})
        for _ in range(FAILED_SIGN_IN_BOUND):
            self.assertEqual(
                sign_in(self.client, EMAIL, WRONG_PASSWORD).status, REJECTED_STATUS
            )

        self.clock.move_by(FAILURE_WINDOW)

        self.assertEqual(sign_in(self.client, EMAIL, PASSWORD).status, SIGNED_IN_STATUS)
