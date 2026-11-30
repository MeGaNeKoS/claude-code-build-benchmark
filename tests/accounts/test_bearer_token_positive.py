from datetime import timedelta

from tests.accounts.accounts_calls import (
    list_tickets_with_authorization,
    parse_timestamp,
)
from tests.support.accounts import sign_in, sign_up
from tests.support.case import ServiceTestCase

EMAIL = "token.holder@ticket-test.org"
PASSWORD = "correct-horse-battery"
ONE_SECOND = timedelta(seconds=1)
OK_STATUS = 200


class BearerTokenPositiveTest(ServiceTestCase):
    def test_token_is_accepted_until_one_second_before_it_expires(self) -> None:
        sign_up(self.client, {"email": EMAIL, "password": PASSWORD})
        issued = sign_in(self.client, EMAIL, PASSWORD).json
        self.clock.set_to(parse_timestamp(issued["expires_at"]) - ONE_SECOND)

        reply = list_tickets_with_authorization(
            self.client, f"Bearer {issued['token']}"
        )

        self.assertEqual(reply.status, OK_STATUS)

    def test_scheme_is_accepted_in_lower_case(self) -> None:
        sign_up(self.client, {"email": EMAIL, "password": PASSWORD})
        issued = sign_in(self.client, EMAIL, PASSWORD).json

        reply = list_tickets_with_authorization(
            self.client, f"bearer {issued['token']}"
        )

        self.assertEqual(reply.status, OK_STATUS)
