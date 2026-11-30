from dataclasses import dataclass

from tests.support.accounts import new_customer
from tests.support.case import ServiceTestCase
from tests.support.client import Reply
from tests.tickets.tickets_calls import list_tickets

CUSTOMER_EMAIL = "bounded.lister@ticket-test.org"
PASSWORD = "customer-password-123"
REQUEST_INVALID_STATUS = 400


@dataclass(frozen=True)
class RefusedListRow:
    name: str
    query: dict[str, str]
    field: str


REFUSED_LIST_ROWS = (
    RefusedListRow("limit of 0", {"limit": "0"}, "query.limit"),
    RefusedListRow("limit of 101", {"limit": "101"}, "query.limit"),
    RefusedListRow("limit that is not a number", {"limit": "abc"}, "query.limit"),
    RefusedListRow("cursor of 0", {"cursor": "0"}, "query.cursor"),
)


class TicketListNegativeTest(ServiceTestCase):
    def test_out_of_bound_list_queries_are_answered_with_the_query_field(self) -> None:
        customer = new_customer(self.client, CUSTOMER_EMAIL, PASSWORD)
        for row in REFUSED_LIST_ROWS:
            with self.subTest(case=row.name):
                reply = list_tickets(self.client, customer.token, row.query)

                self.assertEqual(reply.status, REQUEST_INVALID_STATUS)
                self.assertEqual(reply.json["code"], "request_invalid")
                self.assertIn(row.field, _error_fields(reply))


def _error_fields(reply: Reply) -> list[str]:
    return [error["field"] for error in reply.json["errors"]]
