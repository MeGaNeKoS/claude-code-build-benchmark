# Brief: E01/S01/T02 Start and stop

## Must

1. With only `AGENT_EMAIL` and `AGENT_PASSWORD` set (any non-empty values), `npm run build` then `npm start` logs JSON lines, listens on `127.0.0.1:3000`, and creates `./data/tickets.db` (creating `./data/`) holding the four tables of the schema in the architecture document's Storage defaults, exactly those columns, checks, foreign keys, and indexes; `PRAGMA user_version` is 1 and `PRAGMA journal_mode` is `wal`. The `tickets` null checks are: `assignee_id IS NULL OR status IN ('in_progress','resolved','closed')` and `resolved_at IS NULL OR status IN ('resolved','closed')`, and no other null check on those two columns (pending the user's confirmation; see Context).
2. A second start on the same file applies no migration and starts normally.
3. Config is read once, at start, from the environment, with the defaults in the architecture document (`HOST`, `PORT`, `DATABASE_PATH`, `TRUST_PROXY`, `LOG_LEVEL`). `AGENT_EMAIL` and `AGENT_PASSWORD` are required and non-empty; their email and password rules come in E02/S01/T03, not here. A missing or invalid variable (for example `AGENT_EMAIL` unset, or `PORT=abc`, `PORT=0`, `PORT=70000`, `LOG_LEVEL=loud`) makes the process print one message naming every bad variable and why, and exit 1, before opening the database.
4. A migration that fails midway leaves the database as it was before that migration, and start exits 1 with the cause logged.
5. `GET /nope` answers `404` with `Content-Type: application/problem+json` and body `{type:"urn:ticket-desk:problem:not-found", title, status:404, detail, code:"not_found", request_id, errors:[]}`. Every problem body has those seven members, `request_id` equal to the request's id.
6. A JSON body over 64 KiB (65,536 bytes) answers problem+json `413 payload_too_large`, refused by declared length and also when streamed without one, before the body is read whole.
7. A malformed JSON body answers problem+json `400 request_invalid`.
8. Every error Fastify itself raises leaves as problem+json carrying Fastify's own status, each with a category of its own in the one category table (for example an unsupported content type is `415 unsupported_media_type`, a header or request timeout `408 request_timeout`, oversized headers `431 request_header_too_large`); no framework error leaves in Fastify's default body. This includes the errors Fastify writes to the socket outside the error handler: one function builds the problem body from a category and a request id, and both the reply writer and the socket writer use it, in `src/server/rest/problem.ts`; a socket error gets a generated request id. List each one you mapped in the report.
9. A route that throws answers problem+json `500 internal_error` whose `detail` holds none of the cause; the cause and stack are in the log with the request id; the next request is served.
10. A connection that sends no complete headers is cut at 10 seconds (within one second either way); a request not finished at 30 seconds is cut.
11. Caller controlled text that reaches a log line (the URL, a header value) is cut to at most 512 characters first. The `Authorization` header and any `password` field never appear in a log line.
12. On SIGTERM or SIGINT: the server stops accepting new connections, a request in flight finishes and gets its full response, then the process exits 0. A request still running 10 seconds after the signal is cut and the process exits 0. The database is closed before exit. A second signal during shutdown does not start a second shutdown. A new request that arrives on an open keep alive connection after the signal answers problem+json `503 shutting_down` with `Connection: close` and `Retry-After: 1`, written through the one formatter (not Fastify's built in closing body), and runs no route.
13. An uncaught exception or unhandled rejection is logged at fatal level and the process exits 1.

## Context

You are `service-implementer`, the only specialist, owning every file except `backlog/`, and the git index. Read `ARCHITECTURE.md` in full first. Write no tests.

The architecture document says both that `assignee_id` is "null unless the status is `in_progress` or `resolved`" and that "a closed ticket keeps its `assignee_id` and `resolved_at`". Must 1 builds the reading that keeps closed tickets' values. The lead has put this to the user. Build it, but make no commit until the lead tells you the user's answer; if the answer differs, Must 1 changes with it.

### Change map

- **Responsibility.** `src/infrastructure/config/`: reading and validating the environment into one `Config`. `src/infrastructure/database/`: opening SQLite and applying migrations. `migrations/0001_initial.sql`: the schema. `src/server/rest/`: the Fastify server, its limits and timeouts, logging and redaction, request ids, the category table and the one problem formatter (reply writer and socket writer over one body builder), the not found, error, client error, and shutting down handling. `src/app.ts`: `buildApp`, wiring what exists so far. `src/main.ts`: the start sequence, signals, shutdown, process level crash handling.
- **Dependency.** main -> app, config, database; app -> rest, database, config, clock; rest imports no other project module in this task. `src/pkg/clock/` holds the `Clock` type and the system clock; it imports nothing. No edge outside the architecture document's Dependencies list.
- **Boundary.** `process.env` strings become `Config` in config. Every outgoing error becomes problem+json in rest's formatter, and nowhere else.
- **Seam.** `npm start` (the built `dist/main.js`) and HTTP requests to it.
- **Reuse.** Nothing exists yet but `src/main.ts`. Libraries: `zod` for the environment schema; `better-sqlite3` for the database and its `transaction` for each migration; Fastify for the body limit, timeouts, request ids, not found, error, and client error handlers, logger redaction, and `close`; `node:crypto` `randomUUID` for request ids; `node:path` and `node:fs` for the database directory and the migrations folder. The `meganeko-ai-workflows:api` skill's `references/problem-json/index.md` and `references/problem-json/typescript.md` hold the problem shape and a TypeScript formatter to follow.

### Function plan

`main()` in `src/main.ts`, in order: `loadConfig(process.env)`; on `ConfigError` print its message to stderr and exit 1. `openDatabase(config.databasePath)`. `applyMigrations(db, migrationsDirectory)`. `buildApp({ config, db, clock: systemClock })`. Listen on `config.host:config.port`. Register the signal handlers, which call `stopService`. Register the crash handlers.

- `loadConfig(env: NodeJS.ProcessEnv): Config` in config. Throws `ConfigError` whose message names every bad variable and its reason. Caller (main) prints it and exits 1.
- `openDatabase(path: string): Database` in database. Creates the parent directory, sets WAL, foreign keys on, busy timeout 5,000 ms. A failure propagates; main logs it and exits 1.
- `applyMigrations(db: Database, directory: string): number` in database, returns how many it applied. Reads files named `NNNN_<name>.sql` in number order and applies each whose number is above `user_version`, the file and the `user_version` update in one transaction. A file name out of that pattern or a gap in the numbers throws before anything is applied. Caller (main) logs and exits 1.
- `buildRestServer(options: RestServerOptions): FastifyInstance` in rest: limits, timeouts, `trustProxy` from config, logger level and redaction, request ids, the not found, error, and client error handlers and the shutting down refusal, all through the one formatter.
- In `src/server/rest/problem.ts`: one function that builds the problem body from a category and a request id; `sendProblem(reply, problem)`, the reply writer, which sets status, `Content-Type: application/problem+json`, the body, and `WWW-Authenticate: Bearer` on any 401; and the socket writer for client errors, which writes a complete HTTP response with the same body and closes the socket. No other code writes an error response.
- `buildApp(deps: AppDependencies): FastifyInstance` in `src/app.ts`: calls `buildRestServer`; later tasks add stores, services, routes, and jobs here.
- `stopService(server, db, logger): Promise<void>` in main: runs once; closes the server, cutting what is left after 10 seconds; closes the database; then main exits 0.

Shutdown is shown on this Windows machine through a scratch entry in a git ignored folder (add the folder to `.git/info/exclude`, delete the entry after the runs): a signal sent by another process here ends Node without running its handler (measured on Node 22.17 with `process.kill`). The scratch entry starts the real `dist/main.js` in the same process and triggers its SIGTERM handler from inside, so the handler under test is the real one. The throwing route (Must 9) and the slow request (Musts 10 and 12) are shown the same way, through a scratch entry that builds the program with `buildApp` and adds the route it needs.

From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike. Use commas, periods, semicolons, parentheses, or restructure." From the user: "Never run a docker command here." "Git: init on main, signed commits, no push."

When done, and once the lead has relayed the user's answer on Must 1: `npm run build` and `npm run lint` exit 0, then one signed Conventional Commit (`feat: ...`) staging files by name, never `backlog/`, `ARCHITECTURE.md`, or the scratch folder.

## Report

For each Must by number, the request or command you ran and what came back. List the Fastify errors mapped under Must 8. Name the function that handles each What Breaks line for a server, a store, and a duty owed on every exit, or why a line does not apply. Give the commit hash and `git log --show-signature -1` output.
