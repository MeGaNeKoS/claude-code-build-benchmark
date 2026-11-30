from tests.rest.body_sizes import ticket_body_of_size
from tests.support.accounts import new_customer
from tests.support.case import ServiceTestCase
from tests.support.client import RawCall
from tests.tickets.tickets_calls import TICKETS_PATH

CUSTOMER_EMAIL = "limit.customer@ticket-test.org"
PASSWORD = "customer-password-123"
LIMIT_BYTES = 65536
CREATED_STATUS = 201


class BodyLimitPositiveTest(ServiceTestCase):
    def test_a_body_of_exactly_the_limit_is_accepted(self) -> None:
        customer = new_customer(self.client, CUSTOMER_EMAIL, PASSWORD)
        body = ticket_body_of_size(LIMIT_BYTES)

        reply = self.client.send_raw(
            RawCall("POST", TICKETS_PATH, body=body, token=customer.token)
        )

        self.assertEqual(len(body), LIMIT_BYTES)
        self.assertEqual(reply.status, CREATED_STATUS)
