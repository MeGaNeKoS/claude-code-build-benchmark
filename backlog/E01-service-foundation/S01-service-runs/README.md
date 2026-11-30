# The service runs

As the operator, I can build the service, start it with an environment, and stop it, so the features that follow have a running program to live in.

## Acceptance criteria

- `npm run build` and `npm run lint` pass on a fresh clone after `npm ci`.
- `git log --show-signature` on `main` shows every commit signed with a good signature, and `git remote` prints nothing.
- Started with valid config, the service listens on `HOST:PORT`, creates the database file with the schema, and answers an unknown route with a problem+json `404`.
- Started with a required variable missing, it exits nonzero naming the variable.
- Its shutdown sequence, the one SIGTERM and SIGINT run, exits 0 within 10 seconds.
