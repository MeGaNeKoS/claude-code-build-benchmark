# Expiry

As a person, my waiting entry ends when its slot starts, and old sessions and sign-in failures are cleaned up without anyone doing anything.

## Acceptance criteria

- At each top of the hour and once at startup, every waiting entry whose slot has started becomes `expired`.
- The same run deletes expired sessions and sign-in failures older than 15 minutes.
- Running the job twice in a row changes nothing the second time; a run interrupted by shutdown leaves nothing half done.
- Between runs the job waits for the next hour without spinning; on shutdown it stops within the grace period.
- A job that fails is logged with its cause, and the next hour runs again.
