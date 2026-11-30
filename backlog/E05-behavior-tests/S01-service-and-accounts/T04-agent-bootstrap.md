---
status: done
owner: service-implementer
depends_on: [E05/S01/T03]
---

# Agent bootstrap tests

## Done when

- Tests assert every criterion of E02/S01/T03 a caller can observe: after start, the configured agent signs in and acts as an agent; starting again over the same database keeps one agent and the configured password works; sign up always makes a customer.
- A start whose agent email belongs to a customer, or whose agent fields break the account rules, fails with the message E02/S01/T03 gives and serves nothing.
