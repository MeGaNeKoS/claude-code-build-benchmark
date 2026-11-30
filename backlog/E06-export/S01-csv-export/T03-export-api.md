---
status: done
depends_on: [E06/S01/T02]
---

# Export API

## Done when

- `server/rest` serves the export route, writing rows through `encoding/csv` as they arrive, with the formula guard applied to every cell.
- A failure after the first row cuts the response rather than ending it as a success.
- `httptest` tests cover every story criterion, the 100,000 row case by checking memory stays bounded while reading the body.
