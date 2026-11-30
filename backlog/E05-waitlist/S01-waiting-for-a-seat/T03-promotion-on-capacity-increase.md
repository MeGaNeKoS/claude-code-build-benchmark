---
status: done
depends_on: [E05/S01/T02, E03/S02/T01]
---

# T03 Promotion on capacity increase

## Done when

- A room edit that raises capacity by n promotes up to n waiters, in line order with the same skip rule, in every slot of that room not yet started, in the same transaction as the edit.
- Slots already started get no promotion.
- An edit that does not raise capacity promotes nobody.
