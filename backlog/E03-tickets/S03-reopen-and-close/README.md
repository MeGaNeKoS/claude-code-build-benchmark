# S03 Reopen and close

As a customer, I reopen my resolved ticket when the fix did not hold, for 7 days after it was resolved. After that the ticket is closed and nothing on it changes.

## Acceptance criteria

- The opener reopens a resolved ticket within 7 days of `resolved_at` and it goes back to `open`.
- From 7 days after `resolved_at`, every change to the ticket is refused, whether or not its stored status has moved to `closed` yet.
- A resolved ticket's stored status becomes `closed` within 60 seconds of its 7 days ending.
- Every refusal names its reason.
