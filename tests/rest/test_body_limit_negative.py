from dataclasses import dataclass

from tests.rest.body_sizes import ticket_body_of_size
from tests.support.accounts import new_customer
from tests.support.case import ServiceTestCase
from tests.support.client import RawCall
from tests.tickets.tickets_calls import TICKETS_PATH, list_tickets

CUSTOMER_EMAIL = "oversize.customer@ticket-test.org"
PASSWORD = "customer-password-123"
PAYLOAD_TOO_LARGE_STATUS = 413
PAYLOAD_TOO_LARGE_CODE = "payload_too_large"


@dataclass(frozen=True)
class OversizedBodyRow:
    name: str
    size: int
    chunked: bool


OVERSIZED_BODY_ROWS = (
    OversizedBodyRow("declared length of 65537 bytes", 65537, chunked=False),
    OversizedBodyRow("chunked 70000 bytes", 70000, chunked=True),
)


class BodyLimitNegativeTest(ServiceTestCase):
    def test_an_oversized_body_is_refused_and_creates_no_ticket(self) -> None:
        customer = new_customer(self.client, CUSTOMER_EMAIL, PASSWORD)
        for row in OVERSIZED_BODY_ROWS:
            with self.subTest(case=row.name):
                reply = self.client.send_raw(
                    RawCall(
                        "POST",
                        TICKETS_PATH,
                        body=ticket_body_of_size(row.size),
                        token=customer.token,
                        chunked=row.chunked,
                    )
                )

                self.assertEqual(reply.status, PAYLOAD_TOO_LARGE_STATUS)
                self.assertEqual(reply.json["code"], PAYLOAD_TOO_LARGE_CODE)
                self.assertEqual(
                    list_tickets(self.client, customer.token).json["tickets"], []
                )
