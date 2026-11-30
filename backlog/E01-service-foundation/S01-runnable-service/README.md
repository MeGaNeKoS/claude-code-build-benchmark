# S01 Runnable service

As the operator, I start the service with environment variables and get a running API, or a clear error naming what is wrong, so I can deploy it behind the proxy.

## Acceptance criteria

- With the required variables set, `python -m ticketdesk` from the venv listens on the configured host and port, creates the database file if absent, and logs JSON lines.
- With a required variable missing or invalid, it exits nonzero and the message names the variable.
- Any error the service returns, including an unknown route and a wrong method, is `application/problem+json` in the shape the architecture document gives, with the request id in the body and the `X-Request-ID` header.
- The repository is on `main`, its commits are signed, and the working files listed in the architecture document are excluded through `.git/info/exclude`.
