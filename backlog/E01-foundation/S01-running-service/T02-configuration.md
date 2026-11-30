---
status: done
depends_on: [E01/S01/T01]
---

# Configuration

## Done when

- `infrastructure/config` reads the variables in `ARCHITECTURE.md` (Configuration) through an injected lookup and returns one `Config` or an error naming every bad variable.
- The time zone loads from embedded zone data, so an IANA name works on a machine with no zone database; an unknown name is refused.
- The admin password is checked with the accounts password rule only once that rule exists (E02/S02/T01 wires it); here it must be present and non-empty.
- Positive and negative table tests cover every variable: defaults applied, each required one missing, each malformed.
