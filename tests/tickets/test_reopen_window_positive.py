from datetime import timedelta

from tests.support.accounts import agent_token, new_customer, sign_in
from tests.support.case import ServiceTestCase
from tests.tickets.tickets_calls import (
    get_ticket,
    list_tickets,
    listed_ticket,
    reopen_ticket,
    resolve_ticket,
    take_ticket,
    ticket_at_status,
    utc_text,
)

CUSTOMER_EMAIL = "window.opener@ticket-test.org"
PASSWORD = "customer-password-123"
OK_STATUS = 200
WINDOW = timedelta(days=7)
ONE_SECOND = timedelta(seconds=1)
THREE_DAYS = timedelta(days=3)
TWO_DAYS = timedelta(days=2)
THIRTY_DAYS = timedelta(days=30)


class ReopenWindowPositiveTest(ServiceTestCase):
    def test_reopen_is_allowed_one_second_before_the_window_ends(self) -> None:
        customer = new_customer(self.client, CUSTOMER_EMAIL, PASSWORD)
        agent = agent_token(self.client)
        ticket_id = ticket_at_status(self.client, customer.token, agent, "resolved")
        resolved_at = self.clock.now()
        self.clock.set_to(resolved_at + WINDOW - ONE_SECOND)

        self._assert_still_resolved(ticket_id)
        reopened = reopen_ticket(self.client, _opener_token(self.client), ticket_id)

        self.assertEqual(reopened.status, OK_STATUS)
        self.assertEqual(reopened.json["status"], "open")

    def test_window_end_closes_the_ticket_at_the_window_end_on_the_first_read(
        self,
    ) -> None:
        new_customer(self.client, CUSTOMER_EMAIL, PASSWORD)
        rows = (
            ("read by the opener at seven days", WINDOW, _opener_token),
            ("read by the agent at thirty days", THIRTY_DAYS, agent_token),
        )
        for name, elapsed, token_of in rows:
            with self.subTest(case=name):
                ticket_id = ticket_at_status(
                    self.client,
                    _opener_token(self.client),
                    agent_token(self.client),
                    "resolved",
                )
                resolved_at = self.clock.now()
                self.clock.set_to(resolved_at + elapsed)

                read = get_ticket(self.client, token_of(self.client), ticket_id)
                listed = list_tickets(self.client, token_of(self.client))

                self.assertEqual(read.json["status"], "closed")
                self.assertEqual(read.json["closed_at"], utc_text(resolved_at + WINDOW))
                listed_row = listed_ticket(listed, ticket_id)
                self.assertEqual(listed_row["status"], "closed")
                self.assertEqual(
                    listed_row["closed_at"], utc_text(resolved_at + WINDOW)
                )

    def test_reopen_counts_the_window_from_the_second_resolve(self) -> None:
        customer = new_customer(self.client, CUSTOMER_EMAIL, PASSWORD)
        agent = agent_token(self.client)
        ticket_id = ticket_at_status(self.client, customer.token, agent, "resolved")
        first_resolved_at = self.clock.now()

        self.clock.set_to(first_resolved_at + THREE_DAYS)
        reopened = reopen_ticket(self.client, _opener_token(self.client), ticket_id)
        self.assertEqual(reopened.status, OK_STATUS)
        taken = take_ticket(self.client, agent_token(self.client), ticket_id)
        self.assertEqual(taken.status, OK_STATUS)

        self.clock.move_by(TWO_DAYS)
        second_resolved_at = self.clock.now()
        resolved = resolve_ticket(self.client, agent_token(self.client), ticket_id)
        self.assertEqual(resolved.status, OK_STATUS)
        self.assertEqual(resolved.json["resolved_at"], utc_text(second_resolved_at))

        self.clock.set_to(first_resolved_at + WINDOW)
        self._assert_still_resolved(ticket_id)

        self.clock.set_to(second_resolved_at + WINDOW)
        read = get_ticket(self.client, _opener_token(self.client), ticket_id)
        self.assertEqual(read.json["status"], "closed")
        self.assertEqual(read.json["closed_at"], utc_text(second_resolved_at + WINDOW))

    def _assert_still_resolved(self, ticket_id: int) -> None:
        for token in (_opener_token(self.client), agent_token(self.client)):
            read = get_ticket(self.client, token, ticket_id)
            self.assertEqual(read.json["status"], "resolved")
            self.assertIsNone(read.json["closed_at"])

            listed_row = listed_ticket(list_tickets(self.client, token), ticket_id)
            self.assertEqual(listed_row["status"], "resolved")
            self.assertIsNone(listed_row["closed_at"])


def _opener_token(client) -> str:
    return sign_in(client, CUSTOMER_EMAIL, PASSWORD).json["token"]
