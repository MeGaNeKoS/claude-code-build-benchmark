# Running service

As the operator, I can start the service with environment config, check it is healthy and ready, read its request logs, and stop it without cutting requests in flight.

## Acceptance criteria

- With every required variable set, the service starts, creates or migrates the database file, and listens on the configured address.
- A missing or invalid variable stops startup with a nonzero exit and a message naming the variable.
- `GET /healthz` answers 200; `GET /readyz` answers 200 with the database reachable and 503 without it.
- Every request produces one JSON log line with method, path without query, status, duration, and size, and never a body, token, or password.
- An unknown route, a wrong method, a body over 16 KiB, and a handler panic each get a problem+json response with a stable `code`; the server keeps serving after a panic.
- An interrupt or SIGTERM stops new connections and lets requests in flight finish within 15 s.
