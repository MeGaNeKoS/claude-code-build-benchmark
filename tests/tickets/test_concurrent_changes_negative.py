import sys
from collections import Counter
from functools import partial

from tests.support.accounts import agent_token, new_customer, sign_in
from tests.support.case import ServiceTestCase
from tests.support.client import Client, Reply
from tests.support.together import run_together
from tests.tickets.tickets_calls import (
    get_ticket,
    open_ticket,
    reopen_ticket,
    resolve_ticket,
    take_ticket,
    ticket_at_status,
)

CUSTOMER_EMAIL = "race.opener@ticket-test.org"
PASSWORD = "customer-password-123"
ROUNDS = 20
OK_STATUS = 200
CONFLICT_STATUS = 409
FIRST_REQUEST = "first request won"
SECOND_REQUEST = "second request won"
TAKE_BEFORE_REOPEN = "take before reopen"
TAKE_AFTER_REOPEN = "take after reopen"


class ConcurrentChangesNegativeTest(ServiceTestCase):
    def test_two_takes_of_an_open_ticket_let_exactly_one_win(self) -> None:
        new_customer(self.client, CUSTOMER_EMAIL, PASSWORD)
        opener = _opener_token(self.client)
        agent = agent_token(self.client)
        winners: Counter[str] = Counter()
        for _ in range(ROUNDS):
            ticket_id = open_ticket(
                self.client,
                opener,
                {"title": "Printer on fire", "description": "smoke"},
            ).json["id"]
            take = partial(take_ticket, self.client, agent, ticket_id)

            replies = run_together([take, take])

            winner = _single_winner(replies, "ticket_not_open")
            winners[_request_name(winner)] += 1
            read = get_ticket(self.client, opener, ticket_id).json
            self.assertEqual(read["status"], "in_progress")
            self.assertIsNotNone(read["assignee_id"])
            self.assertEqual(read["assignee_id"], replies[winner].json["assignee_id"])
            self.assertEqual(read["updated_at"], replies[winner].json["updated_at"])
        _record_counts("two takes", winners)

    def test_two_resolves_of_an_in_progress_ticket_let_exactly_one_win(self) -> None:
        new_customer(self.client, CUSTOMER_EMAIL, PASSWORD)
        opener = _opener_token(self.client)
        agent = agent_token(self.client)
        winners: Counter[str] = Counter()
        for _ in range(ROUNDS):
            ticket_id = ticket_at_status(self.client, opener, agent, "in_progress")
            resolve = partial(resolve_ticket, self.client, agent, ticket_id)

            replies = run_together([resolve, resolve])

            winner = _single_winner(replies, "ticket_not_in_progress")
            winners[_request_name(winner)] += 1
            read = get_ticket(self.client, opener, ticket_id).json
            self.assertEqual(read["status"], "resolved")
            self.assertEqual(read["resolved_at"], replies[winner].json["resolved_at"])
        _record_counts("two resolves", winners)

    def test_two_reopens_of_a_resolved_ticket_let_exactly_one_win(self) -> None:
        new_customer(self.client, CUSTOMER_EMAIL, PASSWORD)
        opener = _opener_token(self.client)
        agent = agent_token(self.client)
        winners: Counter[str] = Counter()
        for _ in range(ROUNDS):
            ticket_id = ticket_at_status(self.client, opener, agent, "resolved")
            reopen = partial(reopen_ticket, self.client, opener, ticket_id)

            replies = run_together([reopen, reopen])

            winners[_request_name(_single_winner(replies, "ticket_not_resolved"))] += 1
            read = get_ticket(self.client, opener, ticket_id).json
            self.assertEqual(read["status"], "open")
            self.assertIsNone(read["assignee_id"])
            self.assertIsNone(read["resolved_at"])
        _record_counts("two reopens", winners)

    def test_reopen_and_take_of_a_resolved_ticket_end_in_a_state_the_table_allows(
        self,
    ) -> None:
        new_customer(self.client, CUSTOMER_EMAIL, PASSWORD)
        opener = _opener_token(self.client)
        agent = agent_token(self.client)
        outcomes: Counter[str] = Counter()
        for _ in range(ROUNDS):
            ticket_id = ticket_at_status(self.client, opener, agent, "resolved")
            reopen = partial(reopen_ticket, self.client, opener, ticket_id)
            take = partial(take_ticket, self.client, agent, ticket_id)

            reopened, taken = run_together([reopen, take])

            read = get_ticket(self.client, opener, ticket_id).json
            self.assertEqual(reopened.status, OK_STATUS, reopened.json)
            self.assertIsNone(read["resolved_at"])
            if taken.status == CONFLICT_STATUS:
                self.assertEqual(taken.json["code"], "ticket_not_open")
                self.assertEqual(read["status"], "open")
                self.assertIsNone(read["assignee_id"])
                outcomes[TAKE_BEFORE_REOPEN] += 1
            else:
                self.assertEqual(taken.status, OK_STATUS, taken.json)
                self.assertEqual(read["status"], "in_progress")
                self.assertEqual(read["assignee_id"], taken.json["assignee_id"])
                outcomes[TAKE_AFTER_REOPEN] += 1
        _record_counts("reopen and take", outcomes)


def _opener_token(client: Client) -> str:
    return sign_in(client, CUSTOMER_EMAIL, PASSWORD).json["token"]


def _single_winner(replies: list[Reply], loser_code: str) -> int:
    statuses = sorted(reply.status for reply in replies)
    assert statuses == [OK_STATUS, CONFLICT_STATUS], statuses
    loser = next(reply for reply in replies if reply.status == CONFLICT_STATUS)
    assert loser.json["code"] == loser_code, loser.json
    return next(
        index for index, reply in enumerate(replies) if reply.status == OK_STATUS
    )


def _request_name(winner_index: int) -> str:
    return FIRST_REQUEST if winner_index == 0 else SECOND_REQUEST


def _record_counts(race: str, counts: Counter[str]) -> None:
    print(f"{race}: {dict(counts)}", file=sys.stderr)
