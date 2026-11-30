---
status: done
owner: service
depends_on: [E05/S01/T01]
---

# T02 Sign in and bearer token tests

## Done when

- Positive tests: sign in answers 201 with `token`, `token_type` `Bearer`, and `expires_at` equal to the clock plus 24 hours; the email matches in any letter case; the token is accepted by `GET /tickets` until 1 second before `expires_at`; four failed sign ins and then a correct one leave the next four failures still answering 401.
- Negative tests: a wrong password and an unknown email both answer 401 `invalid_credentials` with `WWW-Authenticate: Bearer` and bodies equal except for `request_id` and `instance`; after five failures for one email, the correct password answers 429 `rate_limited`; 15 minutes after the first failure the correct password signs in again.
- Token refusals on `GET /tickets`: no `Authorization` header is 401 `authorization_required`; a scheme other than Bearer, an empty token, and an unknown token are 401 `authorization_invalid`; a token at exactly `expires_at` is 401 `authorization_invalid`; each carries `WWW-Authenticate: Bearer`.
- Race: ten wrong password sign ins for one email at once give at most five 401 answers and the rest 429 `rate_limited`, and the correct password then answers 429.
- The tests pass in one foreground run of the epic's command, or a failure is filed as a defect task with its output.
