import uuid
from dataclasses import dataclass

from tests.support.accounts import new_customer
from tests.support.case import ServiceTestCase
from tests.support.client import Call

CUSTOMER_EMAIL = "request.id.refused@ticket-test.org"
PASSWORD = "customer-password-123"
REQUEST_ID_HEADER = "X-Request-ID"
MISSING_TICKET_ID = 999999
NOT_FOUND_STATUS = 404
UUID_VERSION = 4


@dataclass(frozen=True)
class RefusedRequestIdRow:
    name: str
    sent: str | None


REFUSED_REQUEST_ID_ROWS = (
    RefusedRequestIdRow("no header", None),
    RefusedRequestIdRow("65 characters", "a" * 65),
    RefusedRequestIdRow("underscore", "abc_def"),
    RefusedRequestIdRow("space", "abc def"),
)


class RequestIdNegativeTest(ServiceTestCase):
    def test_a_refused_request_id_is_replaced_by_a_uuid4(self) -> None:
        customer = new_customer(self.client, CUSTOMER_EMAIL, PASSWORD)
        for row in REFUSED_REQUEST_ID_ROWS:
            with self.subTest(case=row.name):
                headers = {} if row.sent is None else {REQUEST_ID_HEADER: row.sent}

                missing = self.client.send(
                    Call(
                        "GET",
                        f"/tickets/{MISSING_TICKET_ID}",
                        token=customer.token,
                        headers=headers,
                    )
                )

                self.assertEqual(missing.status, NOT_FOUND_STATUS)
                header_id = missing.headers["x-request-id"]
                self.assertEqual(uuid.UUID(header_id).version, UUID_VERSION)
                self.assertEqual(missing.json["request_id"], header_id)
                self.assertNotEqual(header_id, row.sent)
