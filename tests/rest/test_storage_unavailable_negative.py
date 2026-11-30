import time
from collections.abc import Callable
from datetime import timedelta

from tests.support.accounts import new_customer, sign_up
from tests.support.case import ServiceTestCase
from tests.support.client import Reply
from tests.support.write_lock import hold_write_lock
from tests.tickets.tickets_calls import list_tickets, open_ticket

CUSTOMER_EMAIL = "storage.customer@ticket-test.org"
PASSWORD = "customer-password-123"
NEW_EMAIL = "storage.newcomer@ticket-test.org"
BUSY_TIMEOUT = timedelta(seconds=5)
TEST_LIMIT = timedelta(seconds=30)
STORAGE_UNAVAILABLE_STATUS = 503
STORAGE_UNAVAILABLE_CODE = "storage_unavailable"
CREATED_STATUS = 201
PROBLEM_CONTENT_TYPE = "application/problem+json"


class StorageUnavailableNegativeTest(ServiceTestCase):
    def test_ticket_write_under_a_held_lock_answers_503_and_leaves_no_ticket(
        self,
    ) -> None:
        customer = new_customer(self.client, CUSTOMER_EMAIL, PASSWORD)
        ticket = {"title": "Printer on fire", "description": "smoke"}

        with hold_write_lock(self.client.database_path):
            refused, elapsed = _timed(
                lambda: open_ticket(self.client, customer.token, ticket)
            )

        self._assert_storage_unavailable(refused, elapsed)
        self.assertEqual(list_tickets(self.client, customer.token).json["tickets"], [])
        accepted = open_ticket(self.client, customer.token, ticket)
        self.assertEqual(accepted.status, CREATED_STATUS)

    def test_sign_up_under_a_held_lock_answers_503_and_leaves_no_account(self) -> None:
        body = {"email": NEW_EMAIL, "password": PASSWORD}

        with hold_write_lock(self.client.database_path):
            refused, elapsed = _timed(lambda: sign_up(self.client, body))

        self._assert_storage_unavailable(refused, elapsed)
        accepted = sign_up(self.client, body)
        self.assertEqual(accepted.status, CREATED_STATUS)

    def _assert_storage_unavailable(self, reply: Reply, elapsed: float) -> None:
        self.assertEqual(reply.status, STORAGE_UNAVAILABLE_STATUS)
        self.assertEqual(reply.json["code"], STORAGE_UNAVAILABLE_CODE)
        self.assertTrue(reply.headers["content-type"].startswith(PROBLEM_CONTENT_TYPE))
        self.assertGreaterEqual(elapsed, BUSY_TIMEOUT.total_seconds())
        self.assertLess(elapsed, TEST_LIMIT.total_seconds())


def _timed(send: Callable[[], Reply]) -> tuple[Reply, float]:
    started = time.monotonic()
    reply = send()
    return reply, time.monotonic() - started
