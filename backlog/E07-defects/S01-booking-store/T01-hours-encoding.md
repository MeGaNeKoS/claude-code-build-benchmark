---
status: done
depends_on: [E03/S01/T02]
---

# Opening hours stored through encoding/json

Found accepting E03/S01/T02: `repositories/booking/hours.go` builds and parses the stored opening hours text by hand (`fmt.Sprintf`, `strings.Join`, `fmt.Sscanf`), where the brief's boundary named a JSON text of weekday number to open and close, encoded with `encoding/json`. Text another parser reads is built with that format's builder.

## Done when

- `encodeHours` and `decodeHours` use `encoding/json`: a JSON object keyed by weekday number, each value with `open` and `close` members; closed days are absent.
- `decodeHours` refuses malformed JSON, a weekday key outside 0 to 6, and an hour outside 0 to 24, each with a test.
- The existing room round trip tests still pass. No database outside tests holds the old format, so no data migration is needed.
