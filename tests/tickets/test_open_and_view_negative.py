from dataclasses import dataclass

from tests.support.accounts import agent_token, new_customer
from tests.support.case import ServiceTestCase
from tests.support.client import Reply
from tests.tickets.tickets_calls import get_ticket, list_tickets, open_ticket

OPENER_EMAIL = "refused.opener@ticket-test.org"
OTHER_EMAIL = "other.customer@ticket-test.org"
PASSWORD = "customer-password-123"
TITLE = "Printer on fire"
DESCRIPTION = "smoke from the tray"
TITLE_LIMIT = 200
DESCRIPTION_LIMIT = 10000
PERMISSION_REQUIRED_STATUS = 403
NOT_FOUND_STATUS = 404
REQUEST_INVALID_STATUS = 400
PER_REQUEST_FIELDS = ("request_id", "instance")
MISSING_TICKET_ID = 999999


@dataclass(frozen=True)
class RefusedOpenRow:
    name: str
    body: dict[str, object]
    field: str


REFUSED_OPEN_ROWS = (
    RefusedOpenRow(
        "empty title", {"title": "", "description": DESCRIPTION}, "body.title"
    ),
    RefusedOpenRow(
        "title of only spaces",
        {"title": "   ", "description": DESCRIPTION},
        "body.title",
    ),
    RefusedOpenRow(
        "title of 201 characters",
        {"title": "t" * (TITLE_LIMIT + 1), "description": DESCRIPTION},
        "body.title",
    ),
    RefusedOpenRow(
        "empty description", {"title": TITLE, "description": ""}, "body.description"
    ),
    RefusedOpenRow(
        "description of only spaces",
        {"title": TITLE, "description": "   "},
        "body.description",
    ),
    RefusedOpenRow(
        "description of 10001 characters",
        {"title": TITLE, "description": "d" * (DESCRIPTION_LIMIT + 1)},
        "body.description",
    ),
    RefusedOpenRow("title missing", {"description": DESCRIPTION}, "body.title"),
    RefusedOpenRow("description missing", {"title": TITLE}, "body.description"),
    RefusedOpenRow(
        "title as a number", {"title": 42, "description": DESCRIPTION}, "body.title"
    ),
)


class OpenAndViewNegativeTest(ServiceTestCase):
    def test_refused_opens_are_answered_with_the_field_and_create_nothing(self) -> None:
        customer = new_customer(self.client, OPENER_EMAIL, PASSWORD)
        for row in REFUSED_OPEN_ROWS:
            with self.subTest(case=row.name):
                reply = open_ticket(self.client, customer.token, row.body)

                self.assertEqual(reply.status, REQUEST_INVALID_STATUS)
                self.assertEqual(reply.json["code"], "request_invalid")
                self.assertIn(row.field, _error_fields(reply))

        self.assertEqual(list_tickets(self.client, customer.token).json["tickets"], [])

    def test_agent_cannot_open_a_ticket_and_sees_none(self) -> None:
        agent = agent_token(self.client)

        reply = open_ticket(
            self.client, agent, {"title": TITLE, "description": DESCRIPTION}
        )

        self.assertEqual(reply.status, PERMISSION_REQUIRED_STATUS)
        self.assertEqual(reply.json["code"], "permission_required")
        self.assertEqual(list_tickets(self.client, agent).json["tickets"], [])

    def test_hidden_and_missing_tickets_answer_the_same_not_found(self) -> None:
        opener = new_customer(self.client, OPENER_EMAIL, PASSWORD)
        other = new_customer(self.client, OTHER_EMAIL, PASSWORD)
        ticket_id = open_ticket(
            self.client, opener.token, {"title": TITLE, "description": DESCRIPTION}
        ).json["id"]

        hidden = get_ticket(self.client, other.token, ticket_id)
        missing = get_ticket(self.client, opener.token, MISSING_TICKET_ID)

        self.assertEqual(hidden.status, NOT_FOUND_STATUS)
        self.assertEqual(hidden.json["code"], "not_found")
        self.assertEqual(missing.status, NOT_FOUND_STATUS)
        self.assertEqual(missing.json["code"], "not_found")
        self.assertEqual(
            _without_per_request_fields(hidden), _without_per_request_fields(missing)
        )


def _error_fields(reply: Reply) -> list[str]:
    return [error["field"] for error in reply.json["errors"]]


def _without_per_request_fields(reply: Reply) -> dict[str, object]:
    return {
        key: value for key, value in reply.json.items() if key not in PER_REQUEST_FIELDS
    }
