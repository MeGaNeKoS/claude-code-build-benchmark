from tests.support.accounts import new_customer
from tests.support.case import ServiceTestCase
from tests.support.client import Call

CUSTOMER_EMAIL = "request.id.customer@ticket-test.org"
PASSWORD = "customer-password-123"
REQUEST_ID_HEADER = "X-Request-ID"
SHORTEST_REQUEST_ID = "a"
LONGEST_REQUEST_ID = ("req-" * 15) + "abcd"
MISSING_TICKET_ID = 999999
OK_STATUS = 200
NOT_FOUND_STATUS = 404


class RequestIdPositiveTest(ServiceTestCase):
    def test_a_proxy_request_id_is_kept_on_a_200_and_a_404(self) -> None:
        customer = new_customer(self.client, CUSTOMER_EMAIL, PASSWORD)
        for sent in (SHORTEST_REQUEST_ID, LONGEST_REQUEST_ID):
            with self.subTest(request_id=sent):
                listed = self.client.send(
                    Call(
                        "GET",
                        "/tickets",
                        token=customer.token,
                        headers={REQUEST_ID_HEADER: sent},
                    )
                )
                missing = self.client.send(
                    Call(
                        "GET",
                        f"/tickets/{MISSING_TICKET_ID}",
                        token=customer.token,
                        headers={REQUEST_ID_HEADER: sent},
                    )
                )

                self.assertEqual(listed.status, OK_STATUS)
                self.assertEqual(listed.headers["x-request-id"], sent)
                self.assertEqual(missing.status, NOT_FOUND_STATUS)
                self.assertEqual(missing.json["request_id"], sent)
                self.assertEqual(missing.headers["x-request-id"], sent)
