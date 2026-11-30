from collections.abc import Callable

from tests.rest.body_sizes import ticket_body_of_size
from tests.support.accounts import agent_token, new_customer, sign_in, sign_up
from tests.support.case import ServiceTestCase
from tests.support.client import Call, RawCall, Reply
from tests.tickets.tickets_calls import get_ticket, open_ticket

CUSTOMER_EMAIL = "problem.customer@ticket-test.org"
PASSWORD = "customer-password-123"
DUPLICATE_EMAIL = "problem.duplicate@ticket-test.org"
WRONG_PASSWORD = "wrong-password-123"
SIGN_IN_FAILURES_BEFORE_LIMIT = 5
PROBLEM_TYPE_PREFIX = "urn:ticketdesk:problem:"
PROBLEM_CONTENT_TYPE = "application/problem+json"
TICKET_LIST_PATH = "/tickets"
MISSING_TICKET_ID = 999999
OVERSIZED_BODY_BYTES = 70000


class ProblemBodyPositiveTest(ServiceTestCase):
    def test_every_refusal_answers_the_one_problem_body(self) -> None:
        customer = new_customer(self.client, CUSTOMER_EMAIL, PASSWORD)
        agent = agent_token(self.client)
        sign_up(self.client, {"email": DUPLICATE_EMAIL, "password": PASSWORD})
        for _ in range(SIGN_IN_FAILURES_BEFORE_LIMIT):
            sign_in(self.client, CUSTOMER_EMAIL, WRONG_PASSWORD)
        rows: tuple[tuple[int, Callable[[], Reply]], ...] = (
            (
                400,
                lambda: open_ticket(
                    self.client, customer.token, {"title": "", "description": "d"}
                ),
            ),
            (401, lambda: self.client.send(Call("GET", TICKET_LIST_PATH))),
            (
                403,
                lambda: open_ticket(
                    self.client, agent, {"title": "t", "description": "d"}
                ),
            ),
            (404, lambda: get_ticket(self.client, customer.token, MISSING_TICKET_ID)),
            (
                405,
                lambda: self.client.send(
                    Call("PUT", TICKET_LIST_PATH, token=customer.token)
                ),
            ),
            (
                409,
                lambda: sign_up(
                    self.client, {"email": DUPLICATE_EMAIL, "password": PASSWORD}
                ),
            ),
            (
                413,
                lambda: self.client.send_raw(
                    RawCall(
                        "POST",
                        TICKET_LIST_PATH,
                        body=ticket_body_of_size(OVERSIZED_BODY_BYTES),
                        token=customer.token,
                    )
                ),
            ),
            (429, lambda: sign_in(self.client, CUSTOMER_EMAIL, WRONG_PASSWORD)),
        )
        for expected_status, answer in rows:
            with self.subTest(status=expected_status):
                reply = answer()

                self.assertEqual(reply.status, expected_status)
                self._assert_problem_body(reply, expected_status)

    def _assert_problem_body(self, reply: Reply, expected_status: int) -> None:
        self.assertTrue(reply.headers["content-type"].startswith(PROBLEM_CONTENT_TYPE))
        problem = reply.json
        self.assertEqual(problem["status"], expected_status)
        self.assertEqual(
            problem["type"], PROBLEM_TYPE_PREFIX + problem["code"].replace("_", "-")
        )
        self.assertTrue(problem["title"])
        self.assertTrue(problem["detail"])
        self.assertEqual(problem["instance"], f"/problems/{problem['request_id']}")
        self.assertEqual(problem["request_id"], reply.headers["x-request-id"])
        self.assertIsInstance(problem["errors"], list)
