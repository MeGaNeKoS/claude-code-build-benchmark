# Ticket Desk API

The generated [OpenAPI document](openapi.json) describes the JSON shapes and operation responses. The service does not publish OpenAPI, Swagger, or ReDoc endpoints.

## Shared rules

Protected routes use `Authorization: Bearer <token>`. Tokens expire after 24 hours. Error responses use `application/problem+json` with the RFC 9457 fields and the extensions `code`, `request_id`, and `errors`. Every application response includes `X-Request-ID` and `Cache-Control: no-store`.

JSON endpoints require `Content-Type: application/json` with UTF-8. Objects reject duplicate member names and nonstandard JSON constants. Request bodies are limited to 32768 bytes. Body reception has one absolute 10 second deadline. Invalid JSON returns 400, unsupported media types return 415, oversized bodies return 413, and an incomplete body returns 408. These errors include the same Problem shape.

The application admits 32 requests in flight. Application capacity refusals return 429 with `Retry-After`. Uvicorn limits connections to 64. Health paths are `GET /health/live` and `GET /health/ready`. Readiness returns 503 with `Retry-After` when SQLite is temporarily unavailable or migrations are not ready.

## Authentication

`POST /api/v1/auth/signup` accepts `email` and `password`. It returns 202 with an empty body for valid requests, including an already registered email. It has 400, 408, 413, 415, 429, 500, and 503 Problem responses.

`POST /api/v1/auth/signin` accepts `email` and `password`. It returns 200 with `access_token`, `token_type`, and `expires_at`. Unknown email and wrong password share the same 401 response and `WWW-Authenticate: Bearer` header.

## Tickets

`POST /api/v1/tickets` creates a ticket for the authenticated customer. It requires `Idempotency-Key` as a UUID and accepts `title` and `description`. First creation returns 201 with `Location`. A replay with the same key and request returns 200 with the same ticket. Reusing the key with different input returns 409.

`GET /api/v1/tickets` returns a visibility scoped page. `limit` ranges from 1 to 100 and defaults to 25. `cursor` is opaque and scoped to the caller. `Link` identifies the next page when one exists.

`GET /api/v1/tickets/{ticket_id}` returns a visible ticket. Hidden and unknown tickets both return 404.

`POST /api/v1/tickets/{ticket_id}/comments` requires a UUID `Idempotency-Key` and accepts `body`. It returns 201 for a new comment or 200 for an identical replay. A conflicting key returns 409.

`GET /api/v1/tickets/{ticket_id}/comments` returns visible comments with the same pagination rules as ticket listing.

`POST /api/v1/tickets/{ticket_id}/take` assigns an open ticket to the authenticated agent. `POST /api/v1/tickets/{ticket_id}/resolve` resolves a ticket assigned to that agent. The owner can call `POST /api/v1/tickets/{ticket_id}/reopen` before the seven day reopen deadline. Closed tickets cannot be changed.

Ticket and comment operations return 400 for invalid inputs, 401 for missing or invalid authentication, 403 for a forbidden action, 404 for hidden or missing records, 409 for state or idempotency conflicts, 429 for admission limits, and 503 when SQLite is temporarily unavailable. Unsupported methods return 405 with `Allow`.
