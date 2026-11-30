# Brief: E01/S01/T02 Startup and serving

## Must

1. With `TICKET_DESK_DATABASE_PATH` naming a file that does not exist, startup creates it, runs the embedded migrator over `migrations/` (the `_sqlx_migrations` table exists afterwards), and listens. A second start on the same file applies nothing and listens. This task adds no table. If `sqlx::migrate!` refuses an empty `migrations/` folder, stop and report it; do not add a migration to make it build.
2. `TICKET_DESK_DATABASE_PATH` unset uses `./ticket-desk.db`; set to an empty string, the process exits with code 1 before listening and stderr names `TICKET_DESK_DATABASE_PATH`. A path that cannot be opened exits 1 and stderr names the path.
3. `TICKET_DESK_BIND` unset listens on `127.0.0.1:8080`; set to a socket address, listens there; set to anything that does not parse as a socket address (an empty string included), exits 1 before listening and stderr names `TICKET_DESK_BIND` and the value. An address that cannot be bound exits 1 and stderr names the address.
4. `RUST_LOG` unset uses filter `info`; set to a filter `tracing_subscriber::EnvFilter` refuses, exits 1 and stderr names `RUST_LOG`.
5. Every response with status 400 or above is `application/problem+json` with `type`, `title`, `status`, `detail`, `instance` (`/problems/<request id>`), `code`, `request_id`, and `errors` (always an array). This holds for responses produced by axum and by middleware, not only by handlers. Categories, each `type` `urn:ticket-desk:problem:<code with _ replaced by ->`: `request_invalid` 400, `not_found` 404, `method_not_allowed` 405, `payload_too_large` 413, `unsupported_media_type` 415, `request_unprocessable` 422, `internal_error` 500, `service_unavailable` 503. Any other error status reaching the formatter is logged at error level with the status and answered `internal_error` 500.
6. A request to an unknown path answers 404 `not_found`. A known path with a method it does not serve answers 405 `method_not_allowed`.
7. A request whose `Content-Length` exceeds 64 KiB answers 413 `payload_too_large` before its body is read; a chunked body that grows past 64 KiB while a handler reads it answers 413 too.
8. A request still running after 10 seconds answers 503 `service_unavailable` with `detail` saying the request took too long.
9. A handler that panics answers 500 `internal_error` with nothing of the panic in the body; the panic message is logged at error level with the request id, and the next request is served.
10. Every response carries `X-Request-Id`. An incoming value of 1 to 128 bytes, each from `!` (0x21) to `~` (0x7E), is kept; any other incoming value, or none, is replaced by a new UUID. The problem body's `request_id` equals the header.
11. Each request writes exactly one JSON log line to stdout at info level with method, path, status, latency in milliseconds, and request id. The logged path is cut to its first 256 characters.
12. A connection that has not finished sending its request headers 10 seconds after it opened is closed by the server. Only HTTP/1.1 is served.
13. On Ctrl+C (and SIGTERM on Unix): the listener stops accepting at once, so new connections are refused; requests in flight that finish within 20 seconds complete normally; at 20 seconds whatever remains is cut, a warning naming how many connections were cut is logged, and the process exits 0.
14. The database pool is closed on every exit path after it was opened, a failed serve included.
15. Criteria 6 (405), 8, 9, and 13 need a route that does not exist yet. Show them through a scratch entry: a Cargo example under `examples/scratch_*.rs`, with `examples/` added to `.git/info/exclude`, that calls the same `build_router` and `serve_until_shutdown` that `run` calls, passing its own routes (a GET only route, a route that sleeps 15 seconds, a route that sleeps 5 seconds, a route that panics, a route reading a `Json` body, and a route whose response body keeps streaming for 25 seconds after the head is sent, for the 20 second cut). Delete the example before the lint.
16. The commit carries `migrations/.gitkeep`, so a clean clone builds `sqlx::migrate!`.

## Context

You are `implementer-repo`, the only implementer, owning the whole repository. You do not touch `backlog/`. No other subagent writes code.

From the user's request: "Use the Rust toolchain installed here. Never run a docker command here. Git: init on main, signed commits, no push." From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." and "When searching from a shell, use ripgrep: `rg`, and `rg --files` in place of `find`. `grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe." and "Check a file's length with `wc -l` before adding to it."

Load `meganeko-ai-workflows:coding-practices` and work from its Coder Card. Load `meganeko-ai-workflows:git-command` before committing. When accepted work is ready, make one signed commit with a Conventional Commit subject holding this task's files. No test is written: the user asked for none.

Read `ARCHITECTURE.md` first. Its module table, dependency lines, and Libraries table bind this task.

### Change map

- **Responsibility.**
  - `src/lib.rs`: crate root; declares `pub mod app; pub mod server; pub mod infrastructure;` and their submodules. `src/main.rs` only calls `ticket_desk::app::run`.
  - `src/app.rs` (app): loading settings, starting telemetry, opening and migrating the database, binding, serving until shutdown, closing the pool, and `StartupError`.
  - `src/infrastructure/config/mod.rs` (config): reading `TICKET_DESK_BIND`, `TICKET_DESK_DATABASE_PATH`, `RUST_LOG` into `Settings`, and `ConfigError`.
  - `src/infrastructure/telemetry/mod.rs` (telemetry): installing the JSON subscriber with an `EnvFilter`.
  - `src/infrastructure/database/mod.rs` (database): opening the SQLite pool with pragmas, running migrations, and `DatabaseError`.
  - `src/server/rest/` (rest): `mod.rs` builds the router and applies the HTTP policies (limits, timeout, panic catching, request id, request log); `problem.rs` owns `ErrorCode`, the category constants, `AppError`, `ProblemDetails`, and the one formatter; `request_id.rs` owns request id validation.
  - `migrations/`: exists, empty.
- **Dependency.** main -> app; app -> rest, config, database, telemetry; rest, config, database, telemetry import no project module. No other edge.
- **Boundary.** Environment strings to `Settings` in config. Every error response, from any producer, to problem+json in rest's formatter only. Incoming `X-Request-Id` validated in rest.
- **Seam.** The process started as `cargo run`, reached over HTTP; for criteria in Must 15, the scratch example.
- **Reuse.** Nothing exists in the code yet. Library facilities, with features:
  - `tokio` 1 (`rt-multi-thread`, `macros`, `net`, `signal`, `time`): `TcpListener`, `tokio::signal::ctrl_c`, `tokio::signal::unix` on Unix, `tokio::time::timeout`.
  - `axum` 0.8: `Router`, `axum::middleware::from_fn`, `DefaultBodyLimit::max`, `Json`. `axum::serve` offers no header read timeout, so it is not used.
  - `hyper` 1 and `hyper-util` 0.1 (`tokio`, `server-auto`, `server-graceful`, `http1`, plus `server` if the auto builder needs it): `hyper_util::server::conn::auto::Builder` with `.http1()` `.timer(TokioTimer)` and `.header_read_timeout(..)`; `hyper_util::server::graceful::GracefulShutdown` (`watch`, `shutdown`); `hyper_util::service::TowerToHyperService`. A header read timeout without a timer panics at `serve_connection`, per hyper docs.
  - `tower` 0.5 (`timeout`, `util`) and `axum::error_handling::HandleErrorLayer` for the 10 second timeout mapped to `AppError`.
  - `tower-http` 0.6, at least 0.6.7 (`request-id`, `trace`, `limit`, `catch-panic`): `SetRequestIdLayer` with `MakeRequestUuid` (keeps an incoming header as is, so invalid values are removed before it runs), `PropagateRequestIdLayer`, `TraceLayer`, `RequestBodyLimitLayer` (answers 413 on `Content-Length` before reading), `CatchPanicLayer`.
  - `sqlx` 0.8 (`sqlite`, `runtime-tokio`, `migrate`, `macros`): `SqliteConnectOptions` (`filename`, `create_if_missing(true)`, `journal_mode(Wal)`, `foreign_keys(true)`, `busy_timeout`), `SqlitePoolOptions::max_connections`, `sqlx::migrate!("./migrations")`.
  - `serde`, `serde_json`, `thiserror` 2, `tracing`, `tracing-subscriber` (`json`, `env-filter`).

### Function plan

`src/main.rs`
- `#[tokio::main] async fn main() -> ExitCode`: calls `ticket_desk::app::run().await`; `Ok` gives `ExitCode::SUCCESS`; `Err(error)` writes `error` (its `Display`) to stderr with `eprintln!`, because the logger may not be running yet, and gives `ExitCode::from(1)`.

`src/app.rs`
- `pub async fn run() -> Result<(), StartupError>`, in this order:
  1. `config::load_settings()?` (maps to `StartupError::Config`)
  2. `telemetry::install_json_logs(&settings.log_filter)` (failure maps to `StartupError::LogFilter`)
  3. `database::open_database(&settings.database_path).await` (to `StartupError::Database`)
  4. `database::apply_migrations(&pool).await` (to `StartupError::Database`; the pool is closed before returning)
  5. `TcpListener::bind(settings.bind_address).await` (to `StartupError::Bind { address, source }`; the pool is closed before returning)
  6. `rest::build_router(rest::v1_routes())`
  7. `serve_until_shutdown(listener, router, shutdown_requested()).await`
  8. `pool.close().await`, whatever step 7 returned; then step 7's error, if any, as `StartupError::Serve`.
- `pub async fn serve_until_shutdown(listener: TcpListener, router: Router, shutdown: impl Future<Output = ()>) -> std::io::Result<()>`: accepts connections until `shutdown` completes; serves each with the auto builder configured for HTTP/1 only with `TokioTimer` and `HEADER_READ_TIMEOUT` (10 s), watched by one `GracefulShutdown`; an accept error is logged at warn and accepting continues; a connection error is logged at debug. When `shutdown` completes it drops the listener, then waits for `GracefulShutdown::shutdown` under `SHUTDOWN_GRACE` (20 s); when that elapses it logs a warning with the count of cut connections and returns `Ok(())`.
- `async fn shutdown_requested()`: completes on Ctrl+C, or SIGTERM on Unix. A failure to install a handler is logged at error and that handler is treated as never firing.
- `#[derive(Debug, thiserror::Error)] pub enum StartupError { Config(ConfigError), LogFilter(TelemetryError), Database(DatabaseError), Bind { address: SocketAddr, source: io::Error }, Serve(io::Error) }`. `Display` for `LogFilter` starts with `RUST_LOG:`; for `Bind`, names the address.

`src/infrastructure/config/mod.rs`
- `pub struct Settings { pub bind_address: SocketAddr, pub database_path: PathBuf, pub log_filter: String }`
- `pub fn load_settings() -> Result<Settings, ConfigError>`: calls `read_variable` for each name, then `parse_bind_address`, `parse_database_path`, and takes `RUST_LOG` or `DEFAULT_LOG_FILTER`.
- `fn read_variable(name: &'static str) -> Result<Option<String>, ConfigError>`: unset gives `None`; not Unicode gives `ConfigError::Invalid`.
- `fn parse_bind_address(raw: Option<String>) -> Result<SocketAddr, ConfigError>`: `None` gives `DEFAULT_BIND_ADDRESS`; a value that does not parse gives `Invalid` with the value.
- `fn parse_database_path(raw: Option<String>) -> Result<PathBuf, ConfigError>`: `None` gives `DEFAULT_DATABASE_PATH`; empty gives `Invalid`.
- `pub enum ConfigError { Invalid { variable: &'static str, reason: String } }`, `Display` `"{variable}: {reason}"`.
- Constants beside these functions: the three variable names, `DEFAULT_BIND_ADDRESS` `127.0.0.1:8080`, `DEFAULT_DATABASE_PATH` `./ticket-desk.db`, `DEFAULT_LOG_FILTER` `info`.

`src/infrastructure/telemetry/mod.rs`
- `pub fn install_json_logs(filter: &str) -> Result<(), TelemetryError>`: JSON to stdout with the filter; an invalid filter or a subscriber already installed gives `TelemetryError`.

`src/infrastructure/database/mod.rs`
- `pub async fn open_database(path: &Path) -> Result<SqlitePool, DatabaseError>`: the options in Reuse, `BUSY_TIMEOUT` 5 s, `MAX_CONNECTIONS` 8; failure gives `DatabaseError::Open { path, source }`.
- `pub async fn apply_migrations(pool: &SqlitePool) -> Result<(), DatabaseError>`: failure gives `DatabaseError::Migrate(source)`.

`src/server/rest/mod.rs`
- `pub fn v1_routes() -> Router`: the `/v1` routes; none yet, so an empty router nested at `/v1`.
- `pub fn build_router(routes: Router) -> Router`: applies, outermost first: request id normalization, `SetRequestIdLayer`, `PropagateRequestIdLayer`, `TraceLayer` (one info line per response, Must 11), `problem::render_error_responses`, `CatchPanicLayer` with a panic handler that logs and returns `AppError` 500, `HandleErrorLayer` mapping the timeout to `AppError` 503 plus `TimeoutLayer` at `REQUEST_TIMEOUT` (10 s), `RequestBodyLimitLayer` and `DefaultBodyLimit::max` at `MAX_REQUEST_BODY_BYTES` (64 KiB). Layer order may change only where a library needs it to meet a Must; report any change.

`src/server/rest/request_id.rs`
- `fn is_acceptable_request_id(value: &[u8]) -> bool`: 1 to `MAX_REQUEST_ID_BYTES` (128) bytes, each 0x21 to 0x7E.
- `async fn drop_unacceptable_request_id(request: Request, next: Next) -> Response`: removes an `X-Request-Id` that fails the check, then calls `next`.

`src/server/rest/problem.rs`
- `pub struct ErrorCode { name, title, status, problem_type }` and one `pub const` per category in Must 5.
- `pub struct AppError { code: ErrorCode, message: String, field_errors: Vec<ProblemFieldError> }` with `pub fn new(code, message)`, `with_field_errors`. `impl IntoResponse for AppError`: a response with the category's status, an empty body, and the `AppError` stored in the response extensions.
- `pub async fn render_error_responses(request: Request, next: Next) -> Response`: reads the request id from the request, calls `next`, and for any response with status 400 or above calls `problem_response`.
- `fn error_for_response(response: &Response) -> AppError`: the `AppError` in its extensions, or else the category for its status with that category's fixed detail, or else (status not in the table) logs at error and gives `internal_error`.
- `fn problem_response(error: &AppError, request_id: &str) -> Response`: sets the status, `Content-Type: application/problem+json`, the body from `ProblemDetails`, keeps the response's `X-Request-Id`; on a 401 sets `WWW-Authenticate: Bearer`. This is the only function that writes an error body.

### What Breaks, server cases

Handler crash: Must 9. Slow headers: Must 12; slow body: Must 8. Oversized request: Must 7. Stop: Must 13. Caller input in logs: Musts 10 and 11. Concurrent shared state: none in this task. Costly requests: none in this task. Probing and per target bounds: no route yet. Connection tasks started alongside the server: bounded by Must 13, a panicking connection task does not stop the accept loop. Duty on every exit: Must 14.

## Report

Answer each Must by number with the command or request you ran and what came back (status line, headers that matter, body, log line, exit code). For Must 12 say how you held a connection open and when it closed. For Must 13 give the timing. List the functions and types you added, each with its file, and any library feature or layer order you changed from the plan with the reason. Give the commit hash and `git log --show-signature -1` output.
