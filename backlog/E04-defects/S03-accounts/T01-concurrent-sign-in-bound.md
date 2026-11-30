---
status: done
owner: service
depends_on: [E05/S01/T02]
---

# T01 Concurrent wrong sign ins pass the failure bound

## Failing case

`tests.accounts.test_sign_in_negative` `test_concurrent_wrong_passwords_are_bounded_at_five`: ten wrong password sign ins for one email started together all answer 401 `invalid_credentials`, none 429 (`AssertionError: 10 not less than or equal to 5`). The bound check and the failure record are separate steps with the password hash between them, so every concurrent attempt passes the check before any failure is counted.

## Done when

- Ten concurrent wrong sign ins for one email give at most five 401 answers and the rest 429 `rate_limited`, and the right password then answers 429; that test passes.
- A sign in that ends in any other way (success, 503 `server_busy`, 503 `storage_unavailable`) does not count toward the bound and does not hold a place in it afterwards.
- The rest of the suite still passes; `ruff check .` and `mypy --strict ticketdesk` pass; the work is one signed commit.
