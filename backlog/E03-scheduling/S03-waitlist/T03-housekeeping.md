---
status: done
owner: repo-implementer
depends_on: [E03/S03/T02]
---

# T03 Hourly housekeeping

## Done when

- At startup and at each local hour boundary, waiting entries whose slot has started become `expired`, shown with a stand in clock.
- The same run deletes sessions past their expiry and sign in failures older than 15 minutes.
- The job waits for the next boundary without spinning, and a run repeated or cut off midway leaves correct data.
- An interrupt or SIGTERM stops the job within the shutdown window, on the same path as the HTTP server.
- A failed run is logged with its cause and the next boundary runs again.
