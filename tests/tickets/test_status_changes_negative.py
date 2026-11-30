from collections.abc import Callable
from dataclasses import dataclass

from tests.support.accounts import agent_token, new_customer
from tests.support.case import ServiceTestCase
from tests.support.client import Client, Reply
from tests.tickets.tickets_calls import (
    get_ticket,
    reopen_ticket,
    resolve_ticket,
    take_ticket,
    ticket_at_status,
)

OPENER_EMAIL = "status.opener@ticket-test.org"
OTHER_EMAIL = "status.other@ticket-test.org"
PASSWORD = "customer-password-123"
CONFLICT_STATUS = 409
FORBIDDEN_STATUS = 403
NOT_FOUND_STATUS = 404
MISSING_TICKET_ID = 999999
AGENT = "agent"
OPENER = "opener"
Action = Callable[[Client, str, int], Reply]


@dataclass(frozen=True)
class RefusedChangeRow:
    name: str
    start_status: str
    actor: str
    action: Action
    http_status: int
    code: str


REFUSED_CHANGE_ROWS = (
    RefusedChangeRow(
        "take on in_progress",
        "in_progress",
        AGENT,
        take_ticket,
        CONFLICT_STATUS,
        "ticket_not_open",
    ),
    RefusedChangeRow(
        "take on resolved",
        "resolved",
        AGENT,
        take_ticket,
        CONFLICT_STATUS,
        "ticket_not_open",
    ),
    RefusedChangeRow(
        "resolve on open",
        "open",
        AGENT,
        resolve_ticket,
        CONFLICT_STATUS,
        "ticket_not_in_progress",
    ),
    RefusedChangeRow(
        "resolve on resolved",
        "resolved",
        AGENT,
        resolve_ticket,
        CONFLICT_STATUS,
        "ticket_not_in_progress",
    ),
    RefusedChangeRow(
        "reopen on open",
        "open",
        OPENER,
        reopen_ticket,
        CONFLICT_STATUS,
        "ticket_not_resolved",
    ),
    RefusedChangeRow(
        "reopen on in_progress",
        "in_progress",
        OPENER,
        reopen_ticket,
        CONFLICT_STATUS,
        "ticket_not_resolved",
    ),
    RefusedChangeRow(
        "opener take on open",
        "open",
        OPENER,
        take_ticket,
        FORBIDDEN_STATUS,
        "permission_required",
    ),
    RefusedChangeRow(
        "opener resolve on in_progress",
        "in_progress",
        OPENER,
        resolve_ticket,
        FORBIDDEN_STATUS,
        "permission_required",
    ),
    RefusedChangeRow(
        "agent reopen on resolved",
        "resolved",
        AGENT,
        reopen_ticket,
        FORBIDDEN_STATUS,
        "permission_required",
    ),
)

OTHER_CUSTOMER_ROWS = (
    ("take on open", "open", take_ticket),
    ("resolve on in_progress", "in_progress", resolve_ticket),
    ("reopen on resolved", "resolved", reopen_ticket),
)


class StatusChangeNegativeTest(ServiceTestCase):
    def test_refused_changes_name_the_current_status_and_leave_the_ticket_as_it_was(
        self,
    ) -> None:
        opener = new_customer(self.client, OPENER_EMAIL, PASSWORD)
        agent = agent_token(self.client)
        tokens = {AGENT: agent, OPENER: opener.token}
        for row in REFUSED_CHANGE_ROWS:
            with self.subTest(case=row.name):
                ticket_id = ticket_at_status(
                    self.client, opener.token, agent, row.start_status
                )
                before = get_ticket(self.client, opener.token, ticket_id).json

                reply = row.action(self.client, tokens[row.actor], ticket_id)

                self.assertEqual(reply.status, row.http_status)
                self.assertEqual(reply.json["code"], row.code)
                if row.http_status == CONFLICT_STATUS:
                    self.assertIn(f"ticket is {row.start_status}", reply.json["detail"])
                self.assertEqual(
                    get_ticket(self.client, opener.token, ticket_id).json, before
                )

    def test_another_customer_and_a_missing_ticket_answer_not_found(self) -> None:
        opener = new_customer(self.client, OPENER_EMAIL, PASSWORD)
        other = new_customer(self.client, OTHER_EMAIL, PASSWORD)
        agent = agent_token(self.client)
        for name, start_status, action in OTHER_CUSTOMER_ROWS:
            with self.subTest(case=name):
                ticket_id = ticket_at_status(
                    self.client, opener.token, agent, start_status
                )
                before = get_ticket(self.client, opener.token, ticket_id).json

                reply = action(self.client, other.token, ticket_id)

                self.assertEqual(reply.status, NOT_FOUND_STATUS)
                self.assertEqual(reply.json["code"], "not_found")
                self.assertEqual(
                    get_ticket(self.client, opener.token, ticket_id).json, before
                )

        for name, actor_token, action in (
            ("agent take", agent, take_ticket),
            ("agent resolve", agent, resolve_ticket),
            ("opener reopen", opener.token, reopen_ticket),
        ):
            with self.subTest(case=name):
                reply = action(self.client, actor_token, MISSING_TICKET_ID)

                self.assertEqual(reply.status, NOT_FOUND_STATUS)
                self.assertEqual(reply.json["code"], "not_found")
