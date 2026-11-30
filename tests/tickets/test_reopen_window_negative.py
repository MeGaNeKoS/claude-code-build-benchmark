from collections.abc import Callable
from datetime import timedelta

from tests.support.accounts import agent_token, new_customer, sign_in
from tests.support.case import ServiceTestCase
from tests.support.client import Client, Reply
from tests.tickets.tickets_calls import (
    add_comment,
    comment_ids_of,
    get_ticket,
    list_comments,
    reopen_ticket,
    resolve_ticket,
    take_ticket,
    ticket_at_status,
    utc_text,
)

CUSTOMER_EMAIL = "closed.opener@ticket-test.org"
PASSWORD = "customer-password-123"
CONFLICT_STATUS = 409
WINDOW = timedelta(days=7)
LATER_THAN_WINDOW = timedelta(days=8)
NOTE = "a note before the window"
OPENER = "opener"
AGENT = "agent"
CLOSE_FIELDS = ("status", "closed_at", "updated_at")
Write = Callable[[Client, str, int], Reply]


def _comment(client: Client, token: str, ticket_id: int) -> Reply:
    return add_comment(client, token, ticket_id, {"body": NOTE})


WRITE_ROWS = (
    ("opener reopen", OPENER, reopen_ticket),
    ("opener comment", OPENER, _comment),
    ("agent take", AGENT, take_ticket),
    ("agent resolve", AGENT, resolve_ticket),
    ("agent comment", AGENT, _comment),
)


class ReopenWindowNegativeTest(ServiceTestCase):
    def test_writes_at_the_window_end_answer_ticket_closed_and_change_nothing(
        self,
    ) -> None:
        new_customer(self.client, CUSTOMER_EMAIL, PASSWORD)
        for name, actor, write in WRITE_ROWS:
            with self.subTest(case=name):
                opener = _opener_token(self.client)
                ticket_id = _resolved_ticket_with_a_comment(self.client, opener)
                before = get_ticket(self.client, opener, ticket_id).json
                comments_before = comment_ids_of(
                    list_comments(self.client, opener, ticket_id)
                )
                resolved_at = self.clock.now()
                self.clock.set_to(resolved_at + WINDOW)

                reply = write(self.client, _token_of(self.client, actor), ticket_id)

                self.assertEqual(reply.status, CONFLICT_STATUS)
                self.assertEqual(reply.json["code"], "ticket_closed")
                after = get_ticket(
                    self.client, _opener_token(self.client), ticket_id
                ).json
                self.assertEqual(after["status"], "closed")
                self.assertEqual(after["closed_at"], utc_text(resolved_at + WINDOW))
                self.assertEqual(after["updated_at"], utc_text(resolved_at + WINDOW))
                for field in before.keys() - set(CLOSE_FIELDS):
                    self.assertEqual(after[field], before[field])
                self.assertEqual(
                    comment_ids_of(
                        list_comments(
                            self.client, _opener_token(self.client), ticket_id
                        )
                    ),
                    comments_before,
                )

    def test_writes_after_a_stored_closed_read_answer_ticket_closed_and_change_nothing(
        self,
    ) -> None:
        new_customer(self.client, CUSTOMER_EMAIL, PASSWORD)
        for name, actor, write in WRITE_ROWS:
            with self.subTest(case=name):
                opener = _opener_token(self.client)
                ticket_id = _resolved_ticket_with_a_comment(self.client, opener)
                resolved_at = self.clock.now()
                self.clock.set_to(resolved_at + LATER_THAN_WINDOW)
                before = get_ticket(
                    self.client, _opener_token(self.client), ticket_id
                ).json
                comments_before = comment_ids_of(
                    list_comments(self.client, _opener_token(self.client), ticket_id)
                )

                reply = write(self.client, _token_of(self.client, actor), ticket_id)

                self.assertEqual(reply.status, CONFLICT_STATUS)
                self.assertEqual(reply.json["code"], "ticket_closed")
                self.assertEqual(
                    get_ticket(self.client, _opener_token(self.client), ticket_id).json,
                    before,
                )
                self.assertEqual(
                    comment_ids_of(
                        list_comments(
                            self.client, _opener_token(self.client), ticket_id
                        )
                    ),
                    comments_before,
                )


def _opener_token(client: Client) -> str:
    return sign_in(client, CUSTOMER_EMAIL, PASSWORD).json["token"]


def _token_of(client: Client, actor: str) -> str:
    if actor == OPENER:
        return _opener_token(client)
    return agent_token(client)


def _resolved_ticket_with_a_comment(client: Client, opener: str) -> int:
    ticket_id = ticket_at_status(client, opener, agent_token(client), "resolved")
    _comment(client, opener, ticket_id)
    return ticket_id
