from dataclasses import dataclass

from tests.support.accounts import new_customer
from tests.support.case import ServiceTestCase
from tests.support.client import Reply
from tests.tickets.tickets_calls import (
    add_comment,
    comment_ids_of,
    list_comments,
    open_ticket,
)

OPENER_EMAIL = "comment.opener@ticket-test.org"
OTHER_EMAIL = "comment.other@ticket-test.org"
PASSWORD = "customer-password-123"
BODY_LIMIT = 5000
REQUEST_INVALID_STATUS = 400
NOT_FOUND_STATUS = 404
MISSING_TICKET_ID = 999999
FIELD = "body.body"


@dataclass(frozen=True)
class RefusedCommentRow:
    name: str
    body: object


REFUSED_COMMENT_ROWS = (
    RefusedCommentRow("empty body", {"body": ""}),
    RefusedCommentRow("body of only spaces", {"body": "   "}),
    RefusedCommentRow("body of 5001 characters", {"body": "c" * (BODY_LIMIT + 1)}),
    RefusedCommentRow("body missing", {}),
    RefusedCommentRow("body as a number", {"body": 42}),
)


@dataclass(frozen=True)
class RefusedListRow:
    name: str
    query: dict[str, str]
    field: str


REFUSED_LIST_ROWS = (
    RefusedListRow("limit of 0", {"limit": "0"}, "query.limit"),
    RefusedListRow("limit of 101", {"limit": "101"}, "query.limit"),
    RefusedListRow("cursor of 0", {"cursor": "0"}, "query.cursor"),
)


class CommentNegativeTest(ServiceTestCase):
    def test_refused_comments_are_answered_with_the_field_and_add_nothing(self) -> None:
        customer = new_customer(self.client, OPENER_EMAIL, PASSWORD)
        ticket_id = open_ticket(
            self.client,
            customer.token,
            {"title": "Printer on fire", "description": "smoke"},
        ).json["id"]
        for row in REFUSED_COMMENT_ROWS:
            with self.subTest(case=row.name):
                reply = add_comment(self.client, customer.token, ticket_id, row.body)

                self.assertEqual(reply.status, REQUEST_INVALID_STATUS)
                self.assertEqual(reply.json["code"], "request_invalid")
                self.assertIn(FIELD, _error_fields(reply))

        listed = list_comments(self.client, customer.token, ticket_id)
        self.assertEqual(comment_ids_of(listed), [])

    def test_another_customer_and_a_missing_ticket_answer_not_found(self) -> None:
        opener = new_customer(self.client, OPENER_EMAIL, PASSWORD)
        other = new_customer(self.client, OTHER_EMAIL, PASSWORD)
        ticket_id = open_ticket(
            self.client,
            opener.token,
            {"title": "Printer on fire", "description": "smoke"},
        ).json["id"]

        other_comment = add_comment(
            self.client, other.token, ticket_id, {"body": "hello"}
        )
        other_list = list_comments(self.client, other.token, ticket_id)
        missing_comment = add_comment(
            self.client, opener.token, MISSING_TICKET_ID, {"body": "hello"}
        )
        missing_list = list_comments(self.client, opener.token, MISSING_TICKET_ID)

        for reply in (other_comment, other_list, missing_comment, missing_list):
            self.assertEqual(reply.status, NOT_FOUND_STATUS)
            self.assertEqual(reply.json["code"], "not_found")
        self.assertEqual(
            comment_ids_of(list_comments(self.client, opener.token, ticket_id)), []
        )

    def test_out_of_bound_comment_list_queries_are_answered_with_the_query_field(
        self,
    ) -> None:
        customer = new_customer(self.client, OPENER_EMAIL, PASSWORD)
        ticket_id = open_ticket(
            self.client,
            customer.token,
            {"title": "Printer on fire", "description": "smoke"},
        ).json["id"]
        for row in REFUSED_LIST_ROWS:
            with self.subTest(case=row.name):
                reply = list_comments(self.client, customer.token, ticket_id, row.query)

                self.assertEqual(reply.status, REQUEST_INVALID_STATUS)
                self.assertEqual(reply.json["code"], "request_invalid")
                self.assertIn(row.field, _error_fields(reply))


def _error_fields(reply: Reply) -> list[str]:
    return [error["field"] for error in reply.json["errors"]]
