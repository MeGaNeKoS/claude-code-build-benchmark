---
status: done
owner: service
depends_on: [E04/S01/T01]
---

# T01 Test harness and sign up tests

## Done when

- `tests/support/` starts the app as the epic states: fresh SQLite file, stand in clock, free loopback port, waiting for the server to be ready under a time limit that fails the test, and stopping the server and removing the folder on every exit, a failed assertion included.
- Positive tests: sign up answers 201 with the account's `id`, the email lowercased, role `customer`, and `created_at` equal to the clock in whole seconds with `Z`; passwords of exactly 12 and exactly 128 characters are accepted; the new account can sign in.
- Negative tests: an invalid email, a password of 11 and of 129 characters, a missing field, and a non string field each answer 400 `request_invalid` naming the field in `errors`; an email already taken, in any letter case, answers 409 `email_taken`; none of them creates an account (the email can still be signed up, or the original password still signs in).
- Race: two sign ups with one email at once give one 201 and one 409 `email_taken`, and exactly one of the two passwords signs in.
- The tests pass in one foreground run of the epic's command.
