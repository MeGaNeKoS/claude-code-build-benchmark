---
status: done
depends_on: [E06/S01/T03]
---

# One admin route wrapper

Found accepting E06/S01/T03: `registerExportRoutes` in `server/rest/export.go` repeats the `admin` closure of `registerRoomRoutes` in `server/rest/rooms.go` (`requireCaller(deps.Accounts, requireAdmin(h))`). A rule is written once, in the module that owns it.

## Done when

- The admin route wrapper is one function in `server/rest/auth.go`, called by the room routes and the export route; neither register function defines its own.
- The existing admin refusal tests of the room routes and the export route still pass unchanged.
