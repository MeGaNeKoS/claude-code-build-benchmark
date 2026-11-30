from datetime import timedelta

from tests.support.accounts import agent_token, new_customer, sign_in
from tests.support.case import ServiceTestCase
from tests.support.client import Reply
from tests.tickets.tickets_calls import (
    get_ticket,
    open_ticket,
    reopen_ticket,
    resolve_ticket,
    take_ticket,
    utc_text,
)

CUSTOMER_EMAIL = "walker@ticket-test.org"
PASSWORD = "customer-password-123"
TITLE = "Printer on fire"
DESCRIPTION = "smoke from the tray"
OK_STATUS = 200
STEP_GAP = timedelta(minutes=3)
WINDOW = timedelta(days=7)
UNCHANGED_FIELDS = ("owner_id", "title", "description", "created_at")


class StatusChangePositiveTest(ServiceTestCase):
    def test_full_walk_ends_closed_once_the_window_after_the_second_resolve_passes(
        self,
    ) -> None:
        customer = new_customer(self.client, CUSTOMER_EMAIL, PASSWORD)
        agent = agent_token(self.client)
        ticket_id = open_ticket(
            self.client, customer.token, {"title": TITLE, "description": DESCRIPTION}
        ).json["id"]
        opened = get_ticket(self.client, customer.token, ticket_id).json

        self._advance()
        taken = self._change(
            take_ticket(self.client, agent, ticket_id), customer.token, ticket_id
        )
        self.assertEqual(taken["status"], "in_progress")
        assignee_id = taken["assignee_id"]
        self.assertIsNotNone(assignee_id)
        self.assertNotEqual(assignee_id, taken["owner_id"])
        self.assertIsNone(taken["resolved_at"])
        self.assertEqual(taken["updated_at"], utc_text(self.clock.now()))

        self._advance()
        resolved_at = self.clock.now()
        resolved = self._change(
            resolve_ticket(self.client, agent, ticket_id), customer.token, ticket_id
        )
        self.assertEqual(resolved["status"], "resolved")
        self.assertEqual(resolved["assignee_id"], assignee_id)
        self.assertEqual(resolved["resolved_at"], utc_text(resolved_at))
        self.assertEqual(resolved["updated_at"], utc_text(resolved_at))

        self._advance()
        reopened = self._change(
            reopen_ticket(self.client, customer.token, ticket_id),
            customer.token,
            ticket_id,
        )
        self.assertEqual(reopened["status"], "open")
        self.assertIsNone(reopened["assignee_id"])
        self.assertIsNone(reopened["resolved_at"])
        self.assertEqual(reopened["updated_at"], utc_text(self.clock.now()))

        self._advance()
        retaken = self._change(
            take_ticket(self.client, agent, ticket_id), customer.token, ticket_id
        )
        self.assertEqual(retaken["status"], "in_progress")
        self.assertEqual(retaken["assignee_id"], assignee_id)
        self.assertIsNone(retaken["resolved_at"])
        self.assertEqual(retaken["updated_at"], utc_text(self.clock.now()))

        self._advance()
        second_resolved_at = self.clock.now()
        reresolved = self._change(
            resolve_ticket(self.client, agent, ticket_id), customer.token, ticket_id
        )
        self.assertEqual(reresolved["status"], "resolved")
        self.assertEqual(reresolved["assignee_id"], assignee_id)
        self.assertEqual(reresolved["resolved_at"], utc_text(second_resolved_at))
        self.assertEqual(reresolved["updated_at"], utc_text(second_resolved_at))

        closing_at = second_resolved_at + WINDOW
        self.clock.set_to(closing_at)
        fresh_opener_token = sign_in(self.client, CUSTOMER_EMAIL, PASSWORD).json[
            "token"
        ]
        closed = get_ticket(self.client, fresh_opener_token, ticket_id).json
        self.assertEqual(closed["status"], "closed")
        self.assertEqual(closed["closed_at"], utc_text(closing_at))
        self.assertEqual(closed["updated_at"], utc_text(closing_at))
        self.assertEqual(closed["resolved_at"], utc_text(second_resolved_at))
        self.assertEqual(closed["assignee_id"], assignee_id)
        for field in UNCHANGED_FIELDS:
            self.assertEqual(closed[field], opened[field])

    def _advance(self) -> None:
        self.clock.move_by(STEP_GAP)

    def _change(
        self, change: Reply, opener_token: str, ticket_id: int
    ) -> dict[str, object]:
        self.assertEqual(change.status, OK_STATUS)
        read = get_ticket(self.client, opener_token, ticket_id)
        self.assertEqual(change.json, read.json)
        return read.json
