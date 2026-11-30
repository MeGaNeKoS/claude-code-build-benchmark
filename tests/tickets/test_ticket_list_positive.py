from datetime import timedelta

from tests.support.accounts import agent_token, new_customer
from tests.support.case import ServiceTestCase
from tests.support.client import Reply
from tests.tickets.tickets_calls import ids_of, list_tickets, open_ticket

FIRST_EMAIL = "first.lister@ticket-test.org"
SECOND_EMAIL = "second.lister@ticket-test.org"
PASSWORD = "customer-password-123"
ROUNDS = 3
PAGE_SIZE = 2
PAGED_TICKET_COUNT = 5
DEFAULT_PAGE_SIZE = 50
DEFAULT_PAGING_TICKET_COUNT = 51
OK_STATUS = 200
MINUTE = timedelta(minutes=1)


class TicketListPositiveTest(ServiceTestCase):
    def test_each_viewer_sees_their_own_tickets_newest_first(self) -> None:
        first = new_customer(self.client, FIRST_EMAIL, PASSWORD)
        second = new_customer(self.client, SECOND_EMAIL, PASSWORD)
        first_ids, second_ids = [], []
        for _ in range(ROUNDS):
            first_ids.append(_open(self.client, first.token))
            self.clock.move_by(MINUTE)
            second_ids.append(_open(self.client, second.token))
            self.clock.move_by(MINUTE)

        first_list = list_tickets(self.client, first.token)
        second_list = list_tickets(self.client, second.token)
        agent_list = list_tickets(self.client, agent_token(self.client))

        self.assertEqual(ids_of(first_list), sorted(first_ids, reverse=True))
        self.assertEqual(ids_of(second_list), sorted(second_ids, reverse=True))
        self.assertEqual(
            ids_of(agent_list), sorted(first_ids + second_ids, reverse=True)
        )

    def test_limit_and_cursor_page_through_every_ticket_once(self) -> None:
        customer = new_customer(self.client, FIRST_EMAIL, PASSWORD)
        opened = [_open(self.client, customer.token) for _ in range(PAGED_TICKET_COUNT)]

        pages = _every_page(self.client, customer.token, {"limit": str(PAGE_SIZE)})

        self.assertEqual(
            [ticket_id for page in pages for ticket_id in ids_of(page)],
            sorted(opened, reverse=True),
        )
        self.assertIsNone(pages[-1].json["next_cursor"])

    def test_default_page_holds_fifty_and_the_next_page_holds_the_rest(self) -> None:
        customer = new_customer(self.client, FIRST_EMAIL, PASSWORD)
        for _ in range(DEFAULT_PAGING_TICKET_COUNT):
            _open(self.client, customer.token)

        first_page = list_tickets(self.client, customer.token)
        next_page = list_tickets(
            self.client, customer.token, {"cursor": str(first_page.json["next_cursor"])}
        )

        self.assertEqual(first_page.status, OK_STATUS)
        self.assertEqual(len(ids_of(first_page)), DEFAULT_PAGE_SIZE)
        self.assertIsNotNone(first_page.json["next_cursor"])
        self.assertEqual(
            len(ids_of(next_page)), DEFAULT_PAGING_TICKET_COUNT - DEFAULT_PAGE_SIZE
        )
        self.assertIsNone(next_page.json["next_cursor"])


def _open(client, token: str) -> int:
    reply = open_ticket(client, token, {"title": "ticket", "description": "details"})
    return reply.json["id"]


def _every_page(client, token: str, query: dict[str, str]) -> list[Reply]:
    pages = []
    while True:
        page = list_tickets(client, token, query)
        pages.append(page)
        cursor = page.json["next_cursor"]
        if cursor is None:
            return pages
        query = {**query, "cursor": str(cursor)}
