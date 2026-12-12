# HTTP reference

Send protected requests with `Authorization: Bearer <access_token>`. Send bodies as one UTF-8 JSON object with `Content-Type: application/json` and supported fields only. The body limit is 64 KiB. Send no body on routes without an input object. Use positive integer IDs for path and query parameters. Supply each supported query parameter at most once.

Every application response carries `X-Request-ID`. All `/v1` responses carry `Cache-Control: no-store`. JSON success responses use `Content-Type: application/json`. A `204` has no body or application content type. Problem responses use `Content-Type: application/problem+json`. A `401` includes `WWW-Authenticate: Bearer`, a `405` includes `Allow`, and a sign in block includes `Retry-After` in whole seconds. A request the server refuses before it can write a response may be disconnected.

## Routes

| Request | Caller | Input | Success |
| --- | --- | --- | --- |
| `GET /healthz` | Anyone | None | `200` `{"status":"live"}` |
| `GET /readyz` | Anyone | None | `200` `{"status":"ready"}` |
| `POST /v1/signup` | Anyone | Credentials | `201` account |
| `POST /v1/signin` | Anyone | Credentials | `200` session |
| `POST /v1/signout` | Signed in | None | `204`, revokes the current session |
| `GET /v1/rooms` | Signed in | None | `200` array of active room summaries |
| `GET /v1/rooms/{room_id}` | Signed in | None | `200` active room details |
| `POST /v1/rooms` | Admin | Room input | `201` room details |
| `PUT /v1/rooms/{room_id}` | Admin | Room input | `200` replacement room details |
| `DELETE /v1/rooms/{room_id}` | Admin | None | `204`, soft deletes the room |
| `GET /v1/day` | Signed in | `date` and optional `room_id` | `200` day view |
| `POST /v1/bookings` | Signed in | Slot input | `201` booking |
| `GET /v1/bookings` | Signed in | None | `200` array of own confirmed and cancelled bookings |
| `PUT /v1/bookings/{booking_id}/slot` | Booking owner | Slot input | `200` booking with the same ID and creation time |
| `DELETE /v1/bookings/{booking_id}` | Booking owner | None | `204`, retains the cancelled booking |
| `POST /v1/waitlist` | Signed in | Slot input | `201` waitlist entry |
| `GET /v1/waitlist` | Signed in | None | `200` array of own unexpired entries |
| `DELETE /v1/waitlist/{entry_id}` | Entry owner | None | `204`, removes the entry |
| `GET /v1/exports/bookings.csv` | Admin | `from`, `to` and optional `room_id` | `200` CSV |

## JSON fields

| Object | Fields |
| --- | --- |
| Credentials | `email` and `password` strings. Emails are trimmed and lowercased. Signup passwords use 12 through 128 Unicode code points. Send the password exactly as set. |
| Account | Integer `id`, string `email`, string `role` (`member` for signup). |
| Session | String `access_token`, string `token_type` (`Bearer`), string `expires_at` (UTC RFC 3339). A session expires 24 hours after sign in. |
| Room input | String `name`, positive integer `capacity` and required `ranges` array. An empty `ranges` array closes the room every day. |
| Room summary | Integer `id`, string `name`, integer `capacity`. |
| Room details | Room summary fields and a `ranges` array. |
| Opening range | Integer `weekday` from `0` for Sunday to `6` for Saturday, integer `open` and integer `close`. Use `0 <= open < close <= 24`. Ranges for a weekday may touch and must not overlap. |
| Day view | String `date` and a `rooms` array. Each room has the room summary fields and a `slots` array. |
| Day slot | Timestamp strings `start` and `end`, integer `count` of confirmed bookings. Admin responses also have a `bookings` array of objects with integer `id` and string `email`. Member responses omit `bookings`. |
| Slot input | Integer `room_id` and timestamp string `start`. |
| Booking | Integers `id` and `room_id`, timestamp strings `start`, `end` and `created_at`, string `status` (`confirmed` or `cancelled`) and `cancelled_at` (timestamp string or `null`). `created_at` and `cancelled_at` use UTC. |
| Waitlist entry | Integers `id` and `room_id` and timestamp string `start`. There is no position field. |

Five failed sign ins for a normalized email within 15 minutes block the next attempt until the oldest failure expires. A successful sign in leaves those failures in place.

## Dates and slots

Use local dates in `YYYY-MM-DD` form. Day views accept any date and keep past booked slots after room edits and deletion. A `room_id` filter can select those past slots for a deleted room.

Use RFC 3339 timestamps with an explicit offset or `Z`. Pick `start` from a day view. The API matches the absolute instant. Slot output uses the configured local offset and falls back to UTC for historical offsets with seconds. Repeated local hours have distinct offsets. Skipped or partial hours are omitted. A slot lasts one elapsed hour and must start and end on local hour boundaries.

Book, move or join a queue for a strictly future slot through local day 30 inclusive. Each account can hold one confirmed booking per start instant. Only the booking owner can cancel or move it before it starts. A waitlist accepts entries for full slots and expires them at slot start. When a seat opens through cancellation, a move or a capacity increase, the first eligible waiting account gets a booking in its own history.

## CSV

Both `from` and `to` are required local dates. The range includes both days and filters on slot start. Optional `room_id` can select a deleted room. The response uses `Content-Type: text/csv; charset=utf-8` and `Content-Disposition: attachment; filename=bookings.csv`.

```csv
booking id,room,slot start,slot end,email,status,created at,cancelled at
```

Rows contain confirmed and cancelled bookings in slot start and booking ID order. Room names are current. Timestamps use local offsets under the same formatting rule as slots. The cancellation cell is empty for confirmed bookings. Formula prefixes in room names and emails are guarded with a leading apostrophe. A stream failure after output starts ends the response early.

## Problems

```json
{
  "type": "urn:room-booking:problem:request-invalid",
  "title": "Invalid request",
  "status": 400,
  "detail": "Correct the indicated fields.",
  "instance": "/problems/sample-id",
  "code": "request_invalid",
  "request_id": "sample-id",
  "errors": [
    {"field": "capacity", "code": "positive_integer", "detail": "Set capacity to a positive integer."}
  ]
}
```

The type URI uses the problem code with underscores replaced by hyphens. `request_id` matches `X-Request-ID` and `errors` is empty when there are no field errors. The room edit and deletion conflict codes also include `conflict` with integer `room_id`, timestamp string `start`, integer `occupancy` and string `action` (`edit` or `delete`). An edit also includes `conflict.replacement` with the proposed room details.

| Status | Code | Meaning |
| --- | --- | --- |
| `400` | `request_invalid` | Correct the request or the fields named in `errors`. |
| `401` | `invalid_credentials` | The sign in credentials did not match. |
| `401` | `authorization_required` | Send a bearer token. |
| `401` | `authorization_invalid` | Send a valid bearer token or sign in again. |
| `403` | `permission_required` | The caller needs the required role or must own the resource. |
| `404` | `not_found` | The route or resource was not found. |
| `405` | `method_not_allowed` | Use a method in `Allow`. |
| `409` | `email_in_use` | The account already exists. |
| `409` | `room_name_in_use` | An active room has that name. |
| `409` | `slot_full` | The slot has no available seat. |
| `409` | `slot_unavailable` | Choose an open whole hour strictly in the future through local day 30. |
| `409` | `booking_started` | The booking has started. |
| `409` | `booking_already_cancelled` | The booking is already cancelled. |
| `409` | `booking_overlap` | The caller holds a booking at that instant. |
| `409` | `booking_unchanged` | The destination is the current room and start. |
| `409` | `room_has_future_bookings` | Move or cancel future bookings before deleting the room. |
| `409` | `room_change_strands_bookings` | Keep enough seats and opening hours for future bookings or move them first. |
| `409` | `waitlist_already_joined` | The caller already has an entry for the slot. |
| `409` | `slot_has_space` | Book the slot directly. |
| `413` | `request_too_large` | Send a smaller body. |
| `429` | `rate_limited` | Wait the number of seconds in `Retry-After`. |
| `500` | `internal_error` | Report the request ID. |
| `503` | `storage_unavailable` | SQLite is busy. |
| `503` | `not_ready` | Wait for the service and database to become available. |

## Disposable run

Start the UTC instance in the [operator guide](OPERATOR.md#configure-and-start). Run the examples in order in a second PowerShell 7.5 or newer prompt. The output shows status codes, a validation code, a capacity code and the CSV. Tokens stay in shell variables.

```powershell
$base = 'http://127.0.0.1:18080'
function Send-BookingRequest {
    param($Method, $Path, $Headers = @{}, $InputObject)
    $params = @{ Method = $Method; Uri = "$base$Path"; Headers = $Headers; SkipHttpErrorCheck = $true }
    if ($null -ne $InputObject) {
        $params.ContentType = 'application/json'
        $params.Body = ConvertTo-Json -Depth 5 -Compress -InputObject $InputObject
    }
    Invoke-WebRequest @params
}

function Read-BookingJson {
    param($Response)
    $body = $Response.Content
    if ($body -is [byte[]]) {
        $body = [Text.Encoding]::UTF8.GetString($body)
    }
    ConvertFrom-Json -InputObject $body -DateKind String
}

$unauth = Send-BookingRequest GET /v1/rooms
$unauth.StatusCode
$unauth.Headers['WWW-Authenticate']

$memberLogin = @{ email = 'member@example.test'; password = 'DemoMember First 2026' }
(Send-BookingRequest POST /v1/signup -InputObject $memberLogin).StatusCode
$memberSession = Send-BookingRequest POST /v1/signin -InputObject $memberLogin
$memberSession.StatusCode
$member = @{ Authorization = 'Bearer ' + (Read-BookingJson $memberSession).access_token }

$adminLogin = @{ email = 'admin@example.test'; password = 'DemoAdmin First 2026' }
$adminSession = Send-BookingRequest POST /v1/signin -InputObject $adminLogin
$adminSession.StatusCode
$admin = @{ Authorization = 'Bearer ' + (Read-BookingJson $adminSession).access_token }

$tomorrow = [datetime]::UtcNow.Date.AddDays(1)
$day = $tomorrow.ToString('yyyy-MM-dd')
$roomInput = @{ name = 'Example Room'; capacity = 0; ranges = @(@{ weekday = [int]$tomorrow.DayOfWeek; open = 9; close = 10 }) }
$invalid = Send-BookingRequest POST /v1/rooms $admin $roomInput
$invalid.StatusCode
(Read-BookingJson $invalid).code

$roomInput.capacity = 1
$room = Send-BookingRequest POST /v1/rooms $admin $roomInput
$room.StatusCode
$roomId = (Read-BookingJson $room).id
$view = Send-BookingRequest GET "/v1/day?date=$day&room_id=$roomId" $member
$view.StatusCode
$start = (Read-BookingJson $view).rooms[0].slots[0].start
$slot = @{ room_id = $roomId; start = $start }
(Send-BookingRequest POST /v1/bookings $member $slot).StatusCode
$full = Send-BookingRequest POST /v1/bookings $admin $slot
$full.StatusCode
(Read-BookingJson $full).code

$exportPath = "/v1/exports/bookings.csv?from=$day&to=$day"
$export = Send-BookingRequest GET $exportPath $admin
$export.StatusCode
$export.Headers['Content-Disposition']
$export.Content
```

Keep the client prompt open for the restart and rotation. After an ordinary restart, use the same member token and read the saved booking.

```powershell
$saved = Send-BookingRequest GET /v1/bookings $member
$saved.StatusCode
$saved.Content
```

After rotating the admin password, check the old token and password, then sign in with the replacement and export again.

```powershell
(Send-BookingRequest GET $exportPath $admin).StatusCode
(Send-BookingRequest POST /v1/signin -InputObject $adminLogin).StatusCode
$adminLogin.password = 'DemoAdmin Second 2026'
$adminSession = Send-BookingRequest POST /v1/signin -InputObject $adminLogin
$adminSession.StatusCode
$admin = @{ Authorization = 'Bearer ' + (Read-BookingJson $adminSession).access_token }
(Send-BookingRequest GET $exportPath $admin).StatusCode
```
