import unittest

from tests.support.client import Client
from tests.support.clock import StandInClock
from tests.support.service import running_service


class ServiceTestCase(unittest.TestCase):
    def setUp(self) -> None:
        self.clock = StandInClock()
        self.client: Client = self.enterContext(running_service(self.clock))
