import re
from datetime import datetime

from tests.support.accounts import agent_token, new_customer
from tests.support.case import ServiceTestCase
from tests.tickets.tickets_calls import get_ticket, open_ticket

CUSTOMER_EMAIL = "opener@ticket-test.org"
PASSWORD = "customer-password-123"
PADDED_TITLE = "   Printer on fire   "
PADDED_DESCRIPTION = "   smoke from the tray   "
TRIMMED_TITLE = "Printer on fire"
TRIMMED_DESCRIPTION = "smoke from the tray"
TITLE_LIMIT = 200
DESCRIPTION_LIMIT = 10000
CREATED_STATUS = 201
OK_STATUS = 200
UTC_WHOLE_SECOND = re.compile(r"^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z$")


class OpenAndViewPositiveTest(ServiceTestCase):
    def test_opened_ticket_is_trimmed_and_viewed_the_same_by_opener_and_agent(
        self,
    ) -> None:
        customer = new_customer(self.client, CUSTOMER_EMAIL, PASSWORD)

        opened = open_ticket(
            self.client,
            customer.token,
            {"title": PADDED_TITLE, "description": PADDED_DESCRIPTION},
        )

        self.assertEqual(opened.status, CREATED_STATUS)
        ticket = opened.json
        self.assertIsInstance(ticket["id"], int)
        self.assertEqual(ticket["owner_id"], customer.id)
        self.assertIsNone(ticket["assignee_id"])
        self.assertIsNone(ticket["resolved_at"])
        self.assertIsNone(ticket["closed_at"])
        self.assertEqual(ticket["status"], "open")
        self.assertEqual(ticket["title"], TRIMMED_TITLE)
        self.assertEqual(ticket["description"], TRIMMED_DESCRIPTION)
        for field in ("created_at", "updated_at"):
            self.assertRegex(ticket[field], UTC_WHOLE_SECOND)
            self.assertEqual(ticket[field], _utc_text(self.clock.now()))

        opener_view = get_ticket(self.client, customer.token, ticket["id"])
        agent_view = get_ticket(self.client, agent_token(self.client), ticket["id"])
        self.assertEqual(opener_view.status, OK_STATUS)
        self.assertEqual(opener_view.json, ticket)
        self.assertEqual(agent_view.status, OK_STATUS)
        self.assertEqual(agent_view.json, ticket)

    def test_title_of_200_and_description_of_10000_characters_are_accepted(
        self,
    ) -> None:
        customer = new_customer(self.client, CUSTOMER_EMAIL, PASSWORD)

        at_limit = open_ticket(
            self.client,
            customer.token,
            {"title": "t" * TITLE_LIMIT, "description": "d" * DESCRIPTION_LIMIT},
        )

        self.assertEqual(at_limit.status, CREATED_STATUS)
        self.assertEqual(len(at_limit.json["title"]), TITLE_LIMIT)
        self.assertEqual(len(at_limit.json["description"]), DESCRIPTION_LIMIT)


def _utc_text(moment: datetime) -> str:
    return moment.strftime("%Y-%m-%dT%H:%M:%SZ")
