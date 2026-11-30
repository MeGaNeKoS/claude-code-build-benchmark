# S02 Running service

As the operator, I start the service on a bare server behind a TLS proxy from environment variables, check that it is alive and ready, read one log line per request, and stop it without cutting requests in flight.

## Acceptance criteria

- A bad configuration stops startup with a nonzero exit that names the variable.
- A fresh database file is created and migrated at startup; `/healthz` and `/readyz` answer as the architecture states.
- Slow, oversized, and unknown requests are cut or refused within the stated limits, a panic becomes a 500 without stopping the server, and every request logs one JSON line.
- An interrupt lets requests in flight finish within the grace period, then the process exits 0.
