import re
from datetime import timedelta

from tests.support.accounts import agent_token, new_customer
from tests.support.case import ServiceTestCase
from tests.tickets.tickets_calls import (
    add_comment,
    comment_ids_of,
    every_page,
    get_ticket,
    list_comments,
    open_ticket,
    ticket_at_status,
    utc_text,
)

CUSTOMER_EMAIL = "commenter@ticket-test.org"
PASSWORD = "customer-password-123"
PADDED_BODY = "   a note on the printer   "
TRIMMED_BODY = "a note on the printer"
BODY_LIMIT = 5000
COMMENT_COUNT = 5
PAGE_SIZE = 2
CREATED_STATUS = 201
OK_STATUS = 200
MINUTE = timedelta(minutes=1)
UTC_WHOLE_SECOND = re.compile(r"^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z$")
STATUSES = ("open", "in_progress", "resolved")


class CommentPositiveTest(ServiceTestCase):
    def test_opener_and_agent_comment_on_every_status_and_the_ticket_is_unchanged(
        self,
    ) -> None:
        customer = new_customer(self.client, CUSTOMER_EMAIL, PASSWORD)
        agent = agent_token(self.client)
        for status in STATUSES:
            with self.subTest(status=status):
                ticket_id = ticket_at_status(self.client, customer.token, agent, status)
                before = get_ticket(self.client, customer.token, ticket_id).json

                opener_comment = add_comment(
                    self.client, customer.token, ticket_id, {"body": PADDED_BODY}
                ).json
                agent_comment = add_comment(
                    self.client, agent, ticket_id, {"body": PADDED_BODY}
                ).json

                for comment in (opener_comment, agent_comment):
                    self.assertIsInstance(comment["id"], int)
                    self.assertEqual(comment["ticket_id"], ticket_id)
                    self.assertEqual(comment["body"], TRIMMED_BODY)
                    self.assertRegex(comment["created_at"], UTC_WHOLE_SECOND)
                    self.assertEqual(comment["created_at"], utc_text(self.clock.now()))
                self.assertEqual(opener_comment["author_id"], customer.id)
                if status != "open":
                    assignee_id = before["assignee_id"]
                    self.assertIsNotNone(assignee_id)
                    self.assertEqual(agent_comment["author_id"], assignee_id)
                self.assertIsInstance(agent_comment["author_id"], int)

                listed = list_comments(self.client, customer.token, ticket_id)
                self.assertEqual(
                    comment_ids_of(listed), [opener_comment["id"], agent_comment["id"]]
                )
                self.assertEqual(
                    get_ticket(self.client, customer.token, ticket_id).json, before
                )

    def test_body_of_5000_characters_after_trimming_is_accepted(self) -> None:
        customer = new_customer(self.client, CUSTOMER_EMAIL, PASSWORD)
        ticket_id = open_ticket(
            self.client, customer.token, {"title": "t", "description": "d"}
        ).json["id"]

        reply = add_comment(
            self.client, customer.token, ticket_id, {"body": "c" * BODY_LIMIT}
        )

        self.assertEqual(reply.status, CREATED_STATUS)
        self.assertEqual(len(reply.json["body"]), BODY_LIMIT)

    def test_comments_list_oldest_first_and_pages_with_no_repeat_or_gap(self) -> None:
        customer = new_customer(self.client, CUSTOMER_EMAIL, PASSWORD)
        agent = agent_token(self.client)
        ticket_id = open_ticket(
            self.client, customer.token, {"title": "t", "description": "d"}
        ).json["id"]
        posted = []
        for _ in range(COMMENT_COUNT):
            posted.append(
                add_comment(
                    self.client, customer.token, ticket_id, {"body": "note"}
                ).json["id"]
            )
            self.clock.move_by(MINUTE)

        opener_pages = every_page(
            lambda query: list_comments(self.client, customer.token, ticket_id, query),
            {"limit": str(PAGE_SIZE)},
        )
        agent_list = list_comments(self.client, agent, ticket_id)

        self.assertEqual(
            [
                comment_id
                for page in opener_pages
                for comment_id in comment_ids_of(page)
            ],
            posted,
        )
        self.assertIsNone(opener_pages[-1].json["next_cursor"])
        self.assertEqual(comment_ids_of(agent_list), posted)
