from dataclasses import dataclass

from tests.support.accounts import new_customer
from tests.support.case import ServiceTestCase
from tests.support.client import Call, RawCall, Reply
from tests.tickets.tickets_calls import TICKETS_PATH, list_tickets

CUSTOMER_EMAIL = "routing.customer@ticket-test.org"
PASSWORD = "customer-password-123"
NOT_FOUND_STATUS = 404
METHOD_NOT_ALLOWED_STATUS = 405
REQUEST_INVALID_STATUS = 400


@dataclass(frozen=True)
class RoutingRow:
    name: str
    method: str
    path: str
    status: int
    code: str


ROUTING_ROWS = (
    RoutingRow("unknown route", "GET", "/nowhere", NOT_FOUND_STATUS, "not_found"),
    RoutingRow(
        "PUT on the ticket list",
        "PUT",
        TICKETS_PATH,
        METHOD_NOT_ALLOWED_STATUS,
        "method_not_allowed",
    ),
    RoutingRow(
        "DELETE on a ticket",
        "DELETE",
        f"{TICKETS_PATH}/1",
        METHOD_NOT_ALLOWED_STATUS,
        "method_not_allowed",
    ),
)

MALFORMED_BODY_ROWS = (
    ("body that is not JSON", b"{not json"),
    ("JSON array in place of an object", b"[1, 2]"),
    ("empty body", b""),
)


class RoutingNegativeTest(ServiceTestCase):
    def test_unknown_routes_and_wrong_methods_are_refused_with_their_codes(
        self,
    ) -> None:
        customer = new_customer(self.client, CUSTOMER_EMAIL, PASSWORD)
        for row in ROUTING_ROWS:
            with self.subTest(case=row.name):
                reply = self.client.send(
                    Call(row.method, row.path, token=customer.token)
                )

                self._assert_refused(reply, row.status, row.code)

    def test_malformed_ticket_bodies_are_refused_and_create_no_ticket(self) -> None:
        customer = new_customer(self.client, CUSTOMER_EMAIL, PASSWORD)
        for name, body in MALFORMED_BODY_ROWS:
            with self.subTest(case=name):
                reply = self.client.send_raw(
                    RawCall("POST", TICKETS_PATH, body=body, token=customer.token)
                )

                self._assert_refused(reply, REQUEST_INVALID_STATUS, "request_invalid")
        self.assertEqual(list_tickets(self.client, customer.token).json["tickets"], [])

    def _assert_refused(self, reply: Reply, status: int, code: str) -> None:
        self.assertEqual(reply.status, status)
        self.assertEqual(reply.json["code"], code)
