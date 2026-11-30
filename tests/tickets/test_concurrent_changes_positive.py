from collections.abc import Callable
from datetime import timedelta
from functools import partial

from tests.support.accounts import agent_token, new_customer, sign_in
from tests.support.case import ServiceTestCase
from tests.support.client import Client, Reply
from tests.support.together import run_together
from tests.tickets.tickets_calls import (
    add_comment,
    comment_ids_of,
    get_ticket,
    list_comments,
    list_tickets,
    listed_ticket,
    open_ticket,
    ticket_at_status,
    utc_text,
)

CUSTOMER_EMAIL = "race.commenter@ticket-test.org"
PASSWORD = "customer-password-123"
ROUNDS = 20
COMMENTS_PER_AUTHOR = 10
READS_PER_KIND = 5
OK_STATUS = 200
CREATED_STATUS = 201
CONFLICT_STATUS = 409
COMMENT_LIMIT = "100"
WINDOW = timedelta(days=7)


class ConcurrentChangesPositiveTest(ServiceTestCase):
    def test_twenty_comments_at_once_all_land_in_order(self) -> None:
        new_customer(self.client, CUSTOMER_EMAIL, PASSWORD)
        for _ in range(ROUNDS):
            opener = _opener_token(self.client)
            agent = agent_token(self.client)
            ticket_id = open_ticket(
                self.client,
                opener,
                {"title": "Printer on fire", "description": "smoke"},
            ).json["id"]
            before = get_ticket(self.client, opener, ticket_id).json
            bodies = [
                f"opener note {index}" for index in range(COMMENTS_PER_AUTHOR)
            ] + [f"agent note {index}" for index in range(COMMENTS_PER_AUTHOR)]
            actions = [
                partial(add_comment, self.client, opener, ticket_id, {"body": body})
                for body in bodies[:COMMENTS_PER_AUTHOR]
            ] + [
                partial(add_comment, self.client, agent, ticket_id, {"body": body})
                for body in bodies[COMMENTS_PER_AUTHOR:]
            ]

            replies = run_together(actions)

            self.assertEqual({reply.status for reply in replies}, {CREATED_STATUS})
            ids = [reply.json["id"] for reply in replies]
            self.assertEqual(len(set(ids)), len(bodies))
            listed = list_comments(
                self.client, opener, ticket_id, {"limit": COMMENT_LIMIT}
            )
            self.assertEqual(comment_ids_of(listed), sorted(ids))
            self.assertCountEqual([c["body"] for c in listed.json["comments"]], bodies)
            self.assertEqual(get_ticket(self.client, opener, ticket_id).json, before)

    def test_reads_at_the_window_end_all_show_closed_with_one_closed_at(self) -> None:
        new_customer(self.client, CUSTOMER_EMAIL, PASSWORD)
        for _ in range(ROUNDS):
            resolving_opener = _opener_token(self.client)
            resolving_agent = agent_token(self.client)
            ticket_id = ticket_at_status(
                self.client, resolving_opener, resolving_agent, "resolved"
            )
            resolved_at = self.clock.now()
            self.clock.set_to(resolved_at + WINDOW)
            opener = _opener_token(self.client)
            tokens = (opener, agent_token(self.client))
            actions: list[Callable[[], Reply]] = []
            for index in range(READS_PER_KIND):
                actions.append(
                    partial(get_ticket, self.client, tokens[index % 2], ticket_id)
                )
            for index in range(READS_PER_KIND):
                actions.append(partial(list_tickets, self.client, tokens[index % 2]))

            replies = run_together(actions)

            closed_at = utc_text(resolved_at + WINDOW)
            for reply in replies[:READS_PER_KIND]:
                self.assertEqual(reply.status, OK_STATUS)
                self.assertEqual(reply.json["status"], "closed")
                self.assertEqual(reply.json["closed_at"], closed_at)
            for reply in replies[READS_PER_KIND:]:
                self.assertEqual(reply.status, OK_STATUS)
                listed_row = listed_ticket(reply, ticket_id)
                self.assertEqual(listed_row["status"], "closed")
                self.assertEqual(listed_row["closed_at"], closed_at)
            late_comment = add_comment(
                self.client, opener, ticket_id, {"body": "too late"}
            )
            self.assertEqual(late_comment.status, CONFLICT_STATUS)
            self.assertEqual(late_comment.json["code"], "ticket_closed")


def _opener_token(client: Client) -> str:
    return sign_in(client, CUSTOMER_EMAIL, PASSWORD).json["token"]
