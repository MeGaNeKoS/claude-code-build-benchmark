import sqlite3
import unittest
from dataclasses import dataclass
from pathlib import Path
from tempfile import TemporaryDirectory

from tests.accounts.accounts_calls import sign_up
from tests.accounts.startup_calls import (
    AGENT_EMAIL_SETTING,
    AGENT_PASSWORD_SETTING,
    DATABASE_PATH_SETTING,
    PORT_SETTING,
    startup_settings,
)
from tests.support.child import ChildRun, run_entry
from tests.support.clock import StandInClock
from tests.support.service import DATABASE_FILE_NAME, running_service

CONFIGURATION_ERROR_EXIT = 2
STARTUP_ERROR_EXIT = 1
LOG_LEVEL_SETTING = "TICKETDESK_LOG_LEVEL"
HELD_EMAIL = "held.by.customer@ticket-test.org"
CUSTOMER_PASSWORD = "customer-password-123"
TRACEBACK_MARKER = "Traceback"
LOCKED_PROBE_SQL = "BEGIN IMMEDIATE"
ROLLBACK_SQL = "ROLLBACK"


@dataclass(frozen=True)
class RefusedStartRow:
    name: str
    changes: dict[str, str | None]
    exit_code: int
    variable: str


REFUSED_START_ROWS = (
    RefusedStartRow(
        "database path missing",
        {DATABASE_PATH_SETTING: None},
        CONFIGURATION_ERROR_EXIT,
        DATABASE_PATH_SETTING,
    ),
    RefusedStartRow(
        "agent email missing",
        {AGENT_EMAIL_SETTING: None},
        CONFIGURATION_ERROR_EXIT,
        AGENT_EMAIL_SETTING,
    ),
    RefusedStartRow(
        "agent password missing",
        {AGENT_PASSWORD_SETTING: None},
        CONFIGURATION_ERROR_EXIT,
        AGENT_PASSWORD_SETTING,
    ),
    RefusedStartRow(
        "port 0", {PORT_SETTING: "0"}, CONFIGURATION_ERROR_EXIT, PORT_SETTING
    ),
    RefusedStartRow(
        "port not a number",
        {PORT_SETTING: "not-a-port"},
        CONFIGURATION_ERROR_EXIT,
        PORT_SETTING,
    ),
    RefusedStartRow(
        "log level LOUD",
        {LOG_LEVEL_SETTING: "LOUD"},
        CONFIGURATION_ERROR_EXIT,
        LOG_LEVEL_SETTING,
    ),
    RefusedStartRow(
        "agent email not an address",
        {AGENT_EMAIL_SETTING: "not-an-email"},
        STARTUP_ERROR_EXIT,
        AGENT_EMAIL_SETTING,
    ),
    RefusedStartRow(
        "agent password of 11 characters",
        {AGENT_PASSWORD_SETTING: "p" * 11},
        STARTUP_ERROR_EXIT,
        AGENT_PASSWORD_SETTING,
    ),
)


class StartupNegativeTest(unittest.TestCase):
    def setUp(self) -> None:
        folder = self.enterContext(TemporaryDirectory())
        self.database_path = Path(folder) / DATABASE_FILE_NAME

    def test_refused_startup_names_the_variable_and_prints_no_traceback(self) -> None:
        for row in REFUSED_START_ROWS:
            with self.subTest(case=row.name):
                run = run_entry(startup_settings(self.database_path, row.changes))

                self.assert_refused(run, row.exit_code, row.variable)

    def test_agent_email_held_by_a_customer_is_refused(self) -> None:
        with running_service(StandInClock(), self.database_path) as client:
            sign_up(client, {"email": HELD_EMAIL, "password": CUSTOMER_PASSWORD})

        run = run_entry(
            startup_settings(self.database_path, {AGENT_EMAIL_SETTING: HELD_EMAIL})
        )

        self.assert_refused(run, STARTUP_ERROR_EXIT, AGENT_EMAIL_SETTING)

    def test_database_locked_for_the_whole_run_is_refused(self) -> None:
        holder = sqlite3.connect(self.database_path, isolation_level=None)
        try:
            holder.execute(LOCKED_PROBE_SQL)
            run = run_entry(startup_settings(self.database_path))
        finally:
            holder.execute(ROLLBACK_SQL)
            holder.close()

        self.assert_refused(run, STARTUP_ERROR_EXIT, DATABASE_PATH_SETTING)

    def assert_refused(self, run: ChildRun, exit_code: int, variable: str) -> None:
        self.assertEqual(run.exit_code, exit_code, run.stderr)
        self.assertIn(variable, run.stderr)
        self.assertNotIn(TRACEBACK_MARKER, run.stderr)
        self.assertNotIn(TRACEBACK_MARKER, run.stdout)
