---
status: done
depends_on: [E02/S01/T03]
---

# Admin from config

## Done when

- `services/accounts` offers an ensure admin operation that applies the three startup cases of the story in one transaction through the store.
- The admin email and password are checked by the accounts rules when ensure admin runs; `infrastructure/config` stays free of product rules, since it may import nothing in the project.
- `cmd/server` runs it after migrations and before listening; a failure exits nonzero, naming `ROOMBOOKING_ADMIN_EMAIL` or `ROOMBOOKING_ADMIN_PASSWORD` for a rule failure.
- Service tests with a fake store cover the three cases; the cmd test covers the invalid password exit; an `httptest` test shows the configured admin signing in. The admin reaching an admin route and a member getting 403 are tested in E03/S01/T03, with the first admin route.
