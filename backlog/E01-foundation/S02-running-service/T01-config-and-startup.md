---
status: done
owner: repo-implementer
depends_on: [E01/S01/T01]
---

# T01 Config and startup

## Done when

- Each variable in the architecture's Configuration default is read; a missing required variable, an unknown time zone name, an unparsable listen address, or an invalid log level stops startup with a nonzero exit and a message naming the variable. Tested through `app.Build` or the binary in `tests/server`.
- The time zone loads on a machine with no zone database, because `time/tzdata` is linked in.
- Startup on a path with no file creates the database and applies every migration; a second startup on the same file applies none and succeeds.
- `GET /healthz` answers 200 while the process runs. `GET /readyz` answers 200 when the database answers a query and 503 with problem+json when it does not.
- The database runs with WAL, foreign keys on, and a 5 second busy timeout, shown by a test reading the pragmas through the built program's connection.
