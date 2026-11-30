import unittest
from pathlib import Path
from tempfile import TemporaryDirectory

from tests.accounts.accounts_calls import sign_in, sign_up
from tests.support.client import Call
from tests.support.clock import StandInClock
from tests.support.service import (
    AGENT_EMAIL,
    AGENT_PASSWORD,
    DATABASE_FILE_NAME,
    running_service,
)

CUSTOMER_EMAIL = "customer.of.agent@ticket-test.org"
CUSTOMER_PASSWORD = "customer-password-123"
FIRST_AGENT_PASSWORD = "first-agent-password"
SECOND_AGENT_PASSWORD = "second-agent-password"
SIGNED_IN_STATUS = 201
REJECTED_STATUS = 401
OK_STATUS = 200
OPEN_TICKET_BODY = {"title": "printer on fire", "description": "smoke from the tray"}


class AgentSeedingPositiveTest(unittest.TestCase):
    def test_seeded_agent_takes_a_ticket_a_customer_opened(self) -> None:
        with running_service(StandInClock()) as client:
            sign_up(client, {"email": CUSTOMER_EMAIL, "password": CUSTOMER_PASSWORD})
            customer_token = sign_in(client, CUSTOMER_EMAIL, CUSTOMER_PASSWORD).json[
                "token"
            ]
            agent_signed_in = sign_in(client, AGENT_EMAIL, AGENT_PASSWORD)
            self.assertEqual(agent_signed_in.status, SIGNED_IN_STATUS)
            opened = client.send(
                Call("POST", "/tickets", token=customer_token, body=OPEN_TICKET_BODY)
            )

            taken = client.send(
                Call(
                    "POST",
                    f"/tickets/{opened.json['id']}/take",
                    token=agent_signed_in.json["token"],
                )
            )

            self.assertEqual(taken.status, OK_STATUS)
            self.assertEqual(taken.json["status"], "in_progress")
            self.assertIsNotNone(taken.json["assignee_id"])
            self.assertNotEqual(taken.json["assignee_id"], opened.json["owner_id"])

    def test_restart_with_a_new_agent_password_keeps_customers_and_tickets(
        self,
    ) -> None:
        folder = self.enterContext(TemporaryDirectory())
        database_path = Path(folder) / DATABASE_FILE_NAME
        clock = StandInClock()
        with running_service(clock, database_path, FIRST_AGENT_PASSWORD) as client:
            sign_up(client, {"email": CUSTOMER_EMAIL, "password": CUSTOMER_PASSWORD})
            customer_token = sign_in(client, CUSTOMER_EMAIL, CUSTOMER_PASSWORD).json[
                "token"
            ]
            ticket_id = client.send(
                Call("POST", "/tickets", token=customer_token, body=OPEN_TICKET_BODY)
            ).json["id"]

        with running_service(clock, database_path, SECOND_AGENT_PASSWORD) as client:
            with_new_password = sign_in(client, AGENT_EMAIL, SECOND_AGENT_PASSWORD)
            with_old_password = sign_in(client, AGENT_EMAIL, FIRST_AGENT_PASSWORD)
            customer_signed_in = sign_in(client, CUSTOMER_EMAIL, CUSTOMER_PASSWORD)
            ticket = client.send(
                Call(
                    "GET",
                    f"/tickets/{ticket_id}",
                    token=customer_signed_in.json["token"],
                )
            )

        self.assertEqual(with_new_password.status, SIGNED_IN_STATUS)
        self.assertEqual(with_old_password.status, REJECTED_STATUS)
        self.assertEqual(with_old_password.json["code"], "invalid_credentials")
        self.assertEqual(customer_signed_in.status, SIGNED_IN_STATUS)
        self.assertEqual(ticket.status, OK_STATUS)
        self.assertEqual(ticket.json["id"], ticket_id)
