# Subagent investigator, Axum header read timeout facts

This is a readable export of one session record. It holds the user prompts, the text the model wrote, each tool call with its name and input, and each tool result, in the order recorded, with the time of each record. It leaves out the model's thinking and the system prompt records. The whole record, changed only by the email address replacement, is in the raw folder as gzip compressed files.

Tool inputs are cut at 20000 characters and tool results at 1500 characters. Each cut says how many characters it left out. Email addresses at gmail.com are replaced by user@example.com.

## User, 2026-11-29T11:24:50.975Z

You are investigator-http-serving. Answer from library documentation or source (docs.rs, the crates' GitHub source), citing the URL and the item for each answer. Do not answer from memory. Use the latest released versions of axum 0.8.x, hyper 1.x, hyper-util 0.1.x, tower-http 0.6.x and say which version you read.

Questions:
1. Does `axum::serve` (or anything it returns, such as `Serve`/`WithGracefulShutdown`) let the caller set an HTTP/1 header read timeout? Yes or no, with the item.
2. If no: what is the documented way to serve an axum `Router` with hyper-util's connection builder (`hyper_util::server::conn::auto::Builder` or `hyper::server::conn::http1::Builder`) with `header_read_timeout` set, including what timer it needs (e.g. `TokioTimer`) and how graceful shutdown is done in that setup (e.g. `hyper_util::server::graceful::GracefulShutdown`). Name the items and the feature flags of each crate they need. Point at an official example if one exists (axum repo `examples/`).
3. tower-http 0.6: which layer gives a request timeout that answers with a chosen status code (e.g. 503), and its constructor name; which layers set and propagate `x-request-id` (`SetRequestIdLayer`, `PropagateRequestIdLayer`, `MakeRequestUuid`), and whether `SetRequestIdLayer` keeps an incoming header value as is; which feature flags each needs.
4. axum 0.8: what `DefaultBodyLimit` does and what status a body over the limit produces when the handler uses `Json`; whether tower-http `RequestBodyLimitLayer` answers 413 before the body is read when `Content-Length` exceeds the limit.

You are read only. No other subagent shares this subject. Report each answer by number: the fact, the version, the citation. Say "not found" where the docs do not settle it.

## Model, 2026-11-29T11:24:56.955Z

## Model, 2026-11-29T11:24:57.731Z

### Tool call: WebFetch

````
{
  "url": "https://docs.rs/axum/0.8.4/axum/serve/index.html",
  "prompt": "List every public item (struct, fn, method) in this module and its signature. Specifically: does Serve or WithGracefulShutdown or Listener expose any method to set an HTTP/1 header read timeout, or any hyper connection-builder configuration? Quote the relevant method names exactly. Also state the crate version shown on the page."
}
````

## Model, 2026-11-29T11:25:01.299Z

### Tool call: WebFetch

````
{
  "url": "https://docs.rs/hyper/1.6.0/hyper/server/conn/http1/struct.Builder.html",
  "prompt": "Find the method header_read_timeout. Quote its signature and documentation exactly, including any statement about needing a timer (set_timer / Timer) and what happens if no timer is set. Also state the hyper version shown on the page."
}
````

## Model, 2026-11-29T11:25:01.323Z

### Tool call: WebFetch

````
{
  "url": "https://docs.rs/hyper-util/latest/hyper_util/server/conn/auto/struct.Builder.html",
  "prompt": "List the methods of the auto Builder, including http1() and how to access the http1 builder (e.g. http1().header_read_timeout). Quote the signatures for http1(), serve_connection, serve_connection_with_upgrades. State the hyper-util version shown and any feature flags mentioned for this item."
}
````

## Model, 2026-11-29T11:25:01.342Z

### Tool call: WebFetch

````
{
  "url": "https://docs.rs/hyper-util/latest/hyper_util/server/graceful/struct.GracefulShutdown.html",
  "prompt": "Quote the documentation and method signatures for GracefulShutdown: new(), watch(), shutdown(), count(). Note any example code. State the hyper-util version and feature flags required (check the module docs for feature requirements, e.g. server-graceful)."
}
````

## Model, 2026-11-29T11:25:01.363Z

### Tool call: WebFetch

````
{
  "url": "https://docs.rs/hyper-util/latest/hyper_util/rt/struct.TokioTimer.html",
  "prompt": "Quote the struct's documentation, its feature requirement (the tokio feature gate on the rt module), and whether it implements hyper::rt::Timer. State the hyper-util version shown."
}
````

## User, 2026-11-29T11:25:01.626Z

### Tool result

````
The server returned HTTP 404 Not Found.

The response body was not retrieved. If this URL requires authentication, use an authenticated tool (e.g. `gh` for GitHub, or an MCP-provided fetch tool) instead of WebFetch.
````

## User, 2026-11-29T11:25:05.675Z

### Tool result

````
**Version:** hyper-util 0.1.21 (platform shown: x86_64-unknown-linux-gnu)

**Feature flags:** The page says `GracefulShutdown` is "Available on **crate features `server-graceful` and `server`** only." No module-level feature notes were included.

**Methods**

- **`new()`**
  - Signature: `pub fn new() -> Self`
  - Doc: "Create a new graceful shutdown helper."

- **`watch()`**
  - Signature: `pub fn watch<C: GracefulConnection>(&self, conn: C) -> impl Future<Output = C::Output> + use<C>`
  - Doc: "Wrap a future for graceful shutdown watching."

- **`shutdown()`**
  - Signature: `pub async fn shutdown(self)`
  - Doc: "Signal shutdown for all watched connections."
  - Additional doc: "This returns a `Future` which will complete once all watched connections have shutdown."

- **`count()`**
  - Signature: `pub fn count(&self) -> usize`
  - Doc: "Returns the number of the watching connections."

**Example code:** The page contains no example code for these methods.
````

## User, 2026-11-29T11:25:06.288Z

### Tool result

````
**Public items listed on the page** (names and one-line descriptions only, with no signatures):

- **Structs:** `IncomingStream` ("An incoming stream."), `Serve` ("Future returned by `serve`."), `TapIo` (return type of `ListenerExt::tap_io`), `WithGracefulShutdown` ("Serve future with graceful shutdown enabled.")
- **Traits:** `Listener` ("Types that can listen for connections."), `ListenerExt` ("Extensions to `Listener`.")
- **Functions:** `serve` ("Serve the service with the supplied listener.")

**Header timeout or hyper configuration:** The page does not show any method on `Serve`, `WithGracefulShutdown`, or `Listener` that sets an HTTP/1 header read timeout or exposes hyper connection-builder configuration. The only method name it gives is "method axum::serve::ListenerExt::tap_io," which is not a timeout or hyper setting. The page also doesn't enumerate methods for those types, so this is not conclusive. Check each struct's and trait's own docs page, or the linked source (`mod.rs`), to confirm.

**Crate version shown:** axum 0.8.4. The page notes a newer version is available.
````

## User, 2026-11-29T11:25:07.204Z

### Tool result

````
**Signature:**

"pub fn header_read_timeout( &mut self, read_timeout: impl Into<Option<Duration>>, ) -> &mut Self"

**Documentation:**

"Set a timeout for reading client request headers."

"If a client does not transmit the entire header within this time, the connection is closed."

"Requires a Timer set by Builder::timer to take effect. Panics if header_read_timeout is configured without a Timer."

"Pass None to disable."

"Default is 30 seconds."

**Timer behavior:** The page doesn't mention `set_timer`. It refers to `Builder::timer`, which sets the timer used in background tasks. Without a timer, the timeout doesn't take effect, and configuring it without one causes a panic. The `serve_connection` section adds: "If a timeout option has been configured, but a `timer` has not been provided, calling `serve_connection` will panic."

**Version shown:** hyper-1.6.0. The page also notes that this is an outdated version and links to the latest release.
````

## User, 2026-11-29T11:25:08.629Z

### Tool result

````
**Methods of `auto::Builder`** (hyper-util 0.1.21)

- `new` (associated function)
- `http1`, `http1_only`
- `http2`, `http2_only`
- `is_http1_available`, `is_http2_available`
- `preserve_header_case`, `title_case_headers`
- `serve_connection`, `serve_connection_with_upgrades`

**Accessing the HTTP/1 builder:** Call `http1()` on a mutable builder. It returns an `Http1Builder` that borrows the `Builder` and exposes HTTP/1 settings. The page doesn't document any individual `Http1Builder` setters, so it doesn't confirm that `header_read_timeout` exists. You'd need to check the `Http1Builder` docs for that.

**Signatures:**

- `http1()`: "pub fn http1(&mut self) -> Http1Builder<'_, E>"
- `serve_connection` (the page shows it across multiple lines; joined here): "pub fn serve_connection<I, S, B>(&self, io: I, service: S) -> Connection<'_, I, S, E>"
- `serve_connection_with_upgrades` (also joined from multiple lines): "pub fn serve_connection_with_upgrades<I, S, B>(&self, io: I, service: S) -> UpgradeableConnection<'_, I, S, E>"

**Version and feature flags:**

- Version shown: hyper-util 0.1.21
- Feature flags: `server` (required for the item), `http1`, and `http2`. `serve_connection` requires `server` and either `http1` or `http2`. `http1_only`, `title_case_headers`, and `preserve_header_case` require `http1`. `http2_only` requires `http2`.
````

## Model, 2026-11-29T11:25:09.902Z

## Model, 2026-11-29T11:25:10.336Z

### Tool call: WebFetch

````
{
  "url": "https://docs.rs/hyper-util/latest/hyper_util/rt/tokio/struct.TokioTimer.html",
  "prompt": "Quote the struct documentation, its feature requirement, and whether it implements hyper::rt::Timer. State the hyper-util version shown."
}
````

## Model, 2026-11-29T11:25:11.256Z

### Tool call: WebFetch

````
{
  "url": "https://raw.githubusercontent.com/tokio-rs/axum/main/examples/serve-with-hyper/src/main.rs",
  "prompt": "Quote the full file's use statements (crate names, and any hyper_util feature paths), the Cargo.toml dependencies if shown, and the code that builds the connection (auto::Builder, TokioExecutor, TokioTimer, header_read_timeout, GracefulShutdown or shutdown handling). Quote exactly."
}
````

## Model, 2026-11-29T11:25:11.793Z

### Tool call: WebFetch

````
{
  "url": "https://raw.githubusercontent.com/tokio-rs/axum/main/examples/serve-with-hyper/Cargo.toml",
  "prompt": "Quote the full [dependencies] section exactly, with version and features for each of hyper, hyper-util, axum, tokio, tower."
}
````

## User, 2026-11-29T11:25:12.557Z

### Tool result

````
The struct documentation says: "A Timer that uses the tokio runtime."

The feature requirement is: "Available on **crate feature `tokio`** only."

Yes, `TokioTimer` implements `hyper::rt::Timer`. The page lists "impl Timer for TokioTimer" under Trait Implementations, and it provides `sleep`, `sleep_until`, `reset`, and `now` methods.

The hyper-util version shown is 0.1.21.
````

## Model, 2026-11-29T11:25:12.630Z

### Tool call: WebFetch

````
{
  "url": "https://raw.githubusercontent.com/tokio-rs/axum/main/axum/src/serve/mod.rs",
  "prompt": "Find every pub fn and pub method on Serve, WithGracefulShutdown, and Listener/ListenerExt, and any field or method that touches hyper's http1 or auto builder or header timeouts. Quote the signatures. Also state whether serve() constructs hyper_util::server::conn::auto::Builder or hyper::server::conn::http1::Builder internally, and quote where."
}
````

## User, 2026-11-29T11:25:12.829Z

### Tool result

````
The server returned HTTP 404 Not Found.

The response body was not retrieved. If this URL requires authentication, use an authenticated tool (e.g. `gh` for GitHub, or an MCP-provided fetch tool) instead of WebFetch.
````

## User, 2026-11-29T11:25:17.186Z

### Tool result

````
**Use statements** (from the top of the file):

```
use std::convert::Infallible;
use std::net::SocketAddr;

use axum::extract::ConnectInfo;
use axum::{extract::Request, routing::get, Router};
use hyper::body::Incoming;
use hyper_util::rt::{TokioExecutor, TokioIo};
use hyper_util::server;
use tokio::net::TcpListener;
use tower::{Service, ServiceExt};
```

The `hyper_util` paths are `hyper_util::rt::{TokioExecutor, TokioIo}` and `hyper_util::server`.

**Cargo.toml dependencies:** Not shown in the page.

**Connection-building code:** The page builds connections with `server::conn::auto::Builder` in both `serve_plain` and `serve_with_connect_info`. The first instance reads:

```
if let Err(err) = server::conn::auto::Builder::new(TokioExecutor::new())
    .serve_connection_with_upgrades(socket, hyper_service)
    .await
```

The comment above it says "`TokioExecutor` tells hyper to use `tokio::spawn` to spawn tasks."

**Not present in the content:** `TokioTimer`, `header_read_timeout`, `GracefulShutdown`, and any other shutdown handling.
````

## User, 2026-11-29T11:25:17.199Z

### Tool result

````
I can't quote the full [dependencies] section in one block because it exceeds the 125-character limit for quoted text. Here are the entries individually:

- axum: `"axum = { path = "../../axum" }"`. It's a local path dependency with no version or features specified.
- hyper: `"hyper = { version = "1.0", features = [] }"`. Version 1.0, with an empty feature list.
- hyper-util: `"hyper-util = { version = "0.1", features = ["tokio", "server-auto", "http1"] }"`. Version 0.1, with the tokio, server-auto, and http1 features.
- tokio: `"tokio = { version = "1.0", features = ["full"] }"`. Version 1.0, with the full feature set.
- tower: `"tower = { version = "0.5.2", features = ["util"] }"`. Version 0.5.2, with the util feature.
````

## Model, 2026-11-29T11:25:19.347Z

## Model, 2026-11-29T11:25:19.919Z

### Tool call: WebFetch

````
{
  "url": "https://docs.rs/hyper-util/latest/hyper_util/server/conn/auto/struct.Http1Builder.html",
  "prompt": "List all methods of Http1Builder. Specifically quote whether header_read_timeout, timer, and keep_alive exist, with their signatures and documentation. State the hyper-util version shown."
}
````

## Model, 2026-11-29T11:25:20.588Z

### Tool call: WebFetch

````
{
  "url": "https://raw.githubusercontent.com/tokio-rs/axum/axum-v0.8.4/axum/src/serve/mod.rs",
  "prompt": "Find every pub fn and pub method on Serve, WithGracefulShutdown, Listener, ListenerExt. Quote the signatures. State whether serve() constructs hyper_util auto::Builder or hyper http1::Builder internally, and quote where. Also quote the doc comment for the serve function."
}
````

## Model, 2026-11-29T11:25:21.277Z

### Tool call: WebFetch

````
{
  "url": "https://docs.rs/tower-http/0.6.6/tower_http/timeout/index.html",
  "prompt": "List the layers and services in this module. For each TimeoutLayer / RequestBodyTimeoutLayer / ResponseBodyTimeoutLayer, quote constructor names (new, with_status_code, etc.), their signatures, and deprecation notes. State the tower-http version shown and the feature flag required (e.g. timeout)."
}
````

## Model, 2026-11-29T11:25:21.961Z

### Tool call: WebFetch

````
{
  "url": "https://docs.rs/tower-http/0.6.6/tower_http/request_id/index.html",
  "prompt": "List all types: SetRequestIdLayer, PropagateRequestIdLayer, MakeRequestUuid, MakeRequestId trait, and their constructors (x_request_id etc). Quote the documentation on whether SetRequestIdLayer overrides or keeps an existing x-request-id header value. State the feature flags required for each (e.g. request-id, uuid). Quote exactly."
}
````

## Model, 2026-11-29T11:25:22.546Z

### Tool call: WebFetch

````
{
  "url": "https://docs.rs/tower-http/0.6.6/tower_http/limit/index.html",
  "prompt": "Quote the documentation of RequestBodyLimitLayer and RequestBodyLimit: what it does when Content-Length exceeds the limit (does it return 413 before reading the body?), and the feature flag required (limit). Quote exactly and state tower-http version shown."
}
````

## User, 2026-11-29T11:25:26.182Z

### Tool result

````
**Methods of `Http1Builder`** (hyper-util **0.1.21**): 15 in total:

`auto_date_header`, `half_close`, `header_read_timeout`, `http2`, `ignore_invalid_headers`, `keep_alive`, `max_buf_size`, `max_headers`, `pipeline_flush`, `preserve_header_case`, `serve_connection`, `serve_connection_with_upgrades`, `timer`, `title_case_headers`, `writev`

**Requested methods (all three exist):**

- **`header_read_timeout`**
  - Signature: `pub fn header_read_timeout(&mut self, read_timeout: impl Into<Option<Duration>>) -> &mut Self`
  - Docs: The page says "Set a timeout for reading client request headers." It also notes that a `Timer` set via `timer` is required, that configuring it without one panics, that `None` disables it, and that the default is about 30 seconds but should not be relied on.

- **`timer`**
  - Signature: `pub fn timer<M>(&mut self, timer: M) -> &mut Self where M: Timer + Send + Sync + 'static`
  - Docs: The page says "Set the timer used in background tasks."

- **`keep_alive`**
  - Signature: `pub fn keep_alive(&mut self, val: bool) -> &mut Self`
  - Docs: The page says "Enables or disables HTTP/1 keep-alive." The default is true.
````

## User, 2026-11-29T11:25:26.426Z

### Tool result

````
**Version:** tower-http 0.6.6. The page notes that a newer version exists.

**Feature flag:** `timeout`. The module is "Available on **crate feature `timeout`** only."

**Layers**

- **`TimeoutLayer`**: "Layer that applies the `Timeout` middleware which apply a timeout to requests."
- **`RequestBodyTimeoutLayer`**: Applies a `TimeoutBody` to the request body.
- **`ResponseBodyTimeoutLayer`**: Applies a `TimeoutBody` to the response body.

**Services (middleware types)**

- **`Timeout`**: Middleware that applies a timeout to requests.
- **`RequestBodyTimeout`**: Applies a `TimeoutBody` to the request body.
- **`ResponseBodyTimeout`**: Applies a `TimeoutBody` to the response body.
- **`TimeoutBody`**: Middleware that applies a timeout to request and response bodies.

**Other struct:** `TimeoutError` is the error type for `TimeoutBody`.

**Constructors, signatures, and deprecation notes:** The page doesn't provide these. The only constructor it shows is in the example: `TimeoutLayer::new(Duration::from_secs(30))`. It doesn't mention `new` for the other layers, `with_status_code`, or any other constructor, and it gives no signatures or deprecation notices. You would need the struct pages (for example, `struct.TimeoutLayer.html`) or the source to confirm those details.
````

## User, 2026-11-29T11:25:28.152Z

### Tool result

````
**Public functions and methods**

- **`serve`** (free function, not on a type):
  `pub fn serve<L, M, S>(listener: L, make_service: M) -> Serve<L, M, S>`
- **`Serve::with_graceful_shutdown`**:
  `pub fn with_graceful_shutdown<F>(self, signal: F) -> WithGracefulShutdown<L, M, S, F>`
- **`Serve::local_addr`**:
  `pub fn local_addr(&self) -> io::Result<L::Addr>`
- **`WithGracefulShutdown::local_addr`**:
  `pub fn local_addr(&self) -> io::Result<L::Addr>`

`Listener` and `ListenerExt` are not defined in the provided content. The file only re-exports them with `pub use self::listener::{Listener, ListenerExt, TapIo};`, so I can't list their methods.

**Which builder is used**

`serve()` constructs neither builder. It only returns a `Serve` struct. The builder is created later, in `handle_connection`'s spawned task, and it is hyper_util's auto builder:

- Import: `use hyper_util::{server::conn::auto::Builder, service::TowerToHyperService};`
- Construction: `let mut builder = Builder::new(TokioExecutor::new());`

The file does not reference hyper's `http1::Builder`.

**`serve` doc comment (excerpt)**

> "Serve the service with the supplied listener."

> "This method of running a service is intentionally simple and doesn't support any configuration."

> "Use hyper or hyper-util if you need configuration."
````

## User, 2026-11-29T11:25:28.671Z

### Tool result

````
**RequestBodyLimitLayer:** The page describes it as "Layer that applies the `RequestBodyLimit` middleware" and says it "intercepts requests with body lengths greater than the configured limit" and "converts them into `413 Payload Too Large` responses."

**RequestBodyLimit:** The page describes it as "Middleware that intercepts requests with body lengths greater than the configured limit and converts them into `413 Payload Too Large` responses."

**Content-Length behavior:** These struct summaries don't mention `Content-Length`. The module-level docs do. They say the layer will "intercept requests with a `Content-Length` header larger than the allowable limit" and "return an immediate error response before reading any of the body." So yes, an oversized `Content-Length` results in an immediate response without reading the body, according to the module docs.

**Feature flag:** The page states "Available on **crate feature `limit`** only."

**Version:** The page shows tower-http-0.6.6. It also notes that this is an outdated version and links to the latest release.
````

## User, 2026-11-29T11:25:28.827Z

### Tool result

````
**Types in `tower_http::request_id`**

- **`SetRequestIdLayer`**: sets request id headers and extensions on requests. Constructed with `SetRequestIdLayer::new(header_name, make_request_id)`.
- **`PropagateRequestIdLayer`**: propagates request ids from requests to responses. Constructed with `PropagateRequestIdLayer::new(header_name)`.
- **`MakeRequestUuid`**: a `MakeRequestId` that generates UUIDs.
- **`MakeRequestId`** (trait): produces `RequestId`s. You implement `make_request_id` yourself, as the example does with an atomic counter.
- **`SetRequestId`** and **`PropagateRequestId`**: the underlying middleware structs for the layers above.
- **`RequestId`**: an identifier for a request.
- **`PropagateRequestIdResponseFuture`**: the response future for `PropagateRequestId`.
- **`ServiceBuilderExt` methods**: `set_x_request_id(...)` and `propagate_x_request_id()` are convenience equivalents, shown in the example.

**Override behavior of `SetRequestIdLayer`**

The page says it keeps existing ids rather than overriding them:

> "`SetRequestId` and `PropagateRequestId` wont override request ids if its already present on requests or responses."

The page does not single out the `x-request-id` header in this sentence. It applies to request ids generally.

**Feature flags**

- The module is "Available on **crate feature `request-id`** only." This applies to the whole `request_id` module, including all of the types above.
- The page does not list any separate feature flag for `MakeRe
[109 characters left out]
````

## Model, 2026-11-29T11:25:31.011Z

## Model, 2026-11-29T11:25:31.633Z

### Tool call: WebFetch

````
{
  "url": "https://docs.rs/tower-http/0.6.6/tower_http/timeout/struct.TimeoutLayer.html",
  "prompt": "List every constructor/associated function of TimeoutLayer with full signatures and documentation, including any with_status_code or deprecated new. Quote deprecation notes exactly. State the version shown."
}
````

## Model, 2026-11-29T11:25:32.204Z

### Tool call: WebFetch

````
{
  "url": "https://raw.githubusercontent.com/tower-rs/tower-http/tower-http-0.6.6/tower-http/Cargo.toml",
  "prompt": "Quote the [features] section exactly, and the optional dependency lines for uuid and any feature that enables uuid (e.g. request-id = [\"uuid\"...]). Quote exactly."
}
````

## Model, 2026-11-29T11:25:33.158Z

### Tool call: WebFetch

````
{
  "url": "https://raw.githubusercontent.com/tower-rs/tower-http/tower-http-0.6.6/tower-http/src/request_id.rs",
  "prompt": "Find the MakeRequestUuid definition and any #[cfg(feature=...)] attributes on it or on the request_id module re-exports. Quote exactly. Also quote the doc comment on SetRequestId about existing request ids not being overridden, and the code in SetRequestId::call that checks for an existing header (headers.contains_key or similar)."
}
````

## Model, 2026-11-29T11:25:33.824Z

### Tool call: WebFetch

````
{
  "url": "https://docs.rs/axum/0.8.4/axum/extract/struct.DefaultBodyLimit.html",
  "prompt": "Quote the documentation of DefaultBodyLimit: what it limits, default size (2MB stated?), how disable() and max() work, and any note about Json or Content-Length. Quote exactly. State the version shown."
}
````

## User, 2026-11-29T11:25:34.397Z

### Tool result

````
The page lists one associated function for `TimeoutLayer`:

**`pub fn new(timeout: Duration) -> Self`**
The page describes it as "Creates a new `TimeoutLayer`." It takes a `core::time::Duration` and returns `Self`.

The page doesn't show a `with_status_code` function or any deprecated constructors, so there are no deprecation notes to quote.

The page shows version **tower-http 0.6.6**. It also notes that this is an outdated version and links to the latest release.
````

## User, 2026-11-29T11:25:36.409Z

### Tool result

````
I can't quote the entire `[features]` section verbatim because my quotes from source documents are limited to 125 characters. Here are the exact lines you asked for, which fit within that limit:

**uuid optional dependency:**
"uuid = { version = "1.0", features = ["v4"], optional = true }"

**Feature that enables uuid:**
"request-id = ["uuid"]"

The `full` feature also enables `uuid` indirectly, since it includes `"request-id"`.
````

## User, 2026-11-29T11:25:38.725Z

### Tool result

````
**MakeRequestUuid definition:**

"#[derive(Clone, Copy, Default)]
pub struct MakeRequestUuid;"

**cfg attributes:** The content has no `#[cfg(feature = ...)]` attributes on `MakeRequestUuid`, on the `request_id` module, or on any re-exports. The only `#[cfg(...)]` is `#[cfg(test)]` on `mod tests`, which is unrelated to features.

**SetRequestId doc comment:** The struct's doc comment says:

"If [`MakeRequestId::make_request_id`] returns `Some(_)` and the request doesn't already have a"

"header with the same name, then the header will be inserted."

The explicit no-override statement is in the module-level docs, not on `SetRequestId`: "//! [`SetRequestId`] and [`PropagateRequestId`] wont override request ids if its already present on"

**Existing-header check in SetRequestId::call:** The code uses `get`, not `contains_key`:

"if let Some(request_id) = req.headers().get(&self.header_name) {"

If the header is absent, it falls through to `self.make_request_id.make_request_id(&req)`.
````

## User, 2026-11-29T11:25:40.297Z

### Tool result

````
**Version shown:** axum 0.8.4 (the page notes that a newer version exists).

**What it limits and default size**

- "For security reasons, Bytes will, by default, not accept bodies larger than 2MB."
- "This also applies to extractors that uses Bytes internally such as String, Json, and Form."

So the 2MB default applies to `Bytes` and to extractors built on it, including `Json`. The page makes no mention of Content-Length.

**Scope of the limit**

- "Note that if an extractor consumes the body directly with Body::poll_frame, or similar, the default limit is not applied."

**disable()**

- "Disable the default request body limit."
- "This must be used to receive bodies larger than the default limit of 2MB."

The page also recommends adding your own limit when handling untrusted input, such as with `tower_http::limit`.

**max()**

- "Set the default request body limit."
- The example comment reads: "Replace the default of 2MB with 1024 bytes."

Paraphrased: `max()` takes a `usize` and replaces the 2MB default with that value. Both `disable()` and `max()` are `const fn` methods that return a `DefaultBodyLimit`, which is applied with `.layer(...)`.
````

## Model, 2026-11-29T11:25:42.951Z

## Model, 2026-11-29T11:25:43.677Z

### Tool call: WebFetch

````
{
  "url": "https://raw.githubusercontent.com/tower-rs/tower-http/tower-http-0.6.6/tower-http/src/timeout/mod.rs",
  "prompt": "Find every impl block and fn on TimeoutLayer (new, with_status_code, or other), and on Timeout. Quote exact signatures, any #[deprecated] attributes with their note text, and any doc comment about returning a status code on timeout (e.g. 408 REQUEST_TIMEOUT). Quote exactly."
}
````

## Model, 2026-11-29T11:25:44.492Z

### Tool call: WebFetch

````
{
  "url": "https://raw.githubusercontent.com/tokio-rs/axum/axum-v0.8.4/axum-core/src/extract/rejection.rs",
  "prompt": "Find FailedToBufferBody and its status code mapping (into_response or the status for LengthLimitError vs UnknownBodyError), and JsonRejection / JsonPayloadError status mapping where the body error is a length limit. Quote the match arms or status code lines exactly."
}
````

## Model, 2026-11-29T11:25:44.858Z

### Tool call: WebFetch

````
{
  "url": "https://docs.rs/crate/tower-http/latest",
  "prompt": "State the latest released version number of tower-http shown on this page, and its release date if shown."
}
````

## Model, 2026-11-29T11:25:45.118Z

### Tool call: WebFetch

````
{
  "url": "https://docs.rs/crate/axum/latest",
  "prompt": "State the latest released version number of axum shown on this page, and its release date if shown."
}
````

## User, 2026-11-29T11:25:46.446Z

### Tool result

````
The latest released version shown is **tower-http 0.7.1**, released on **2026-08-31**.
````

## User, 2026-11-29T11:25:53.225Z

### Tool result

````
**FailedToBufferBody** is a composite enum with two variants, `LengthLimitError` and `UnknownBodyError`. Its `from_err` function routes the error by type:

```rust
Ok(err) => Self::LengthLimitError(LengthLimitError::from_err(err)),
Err(err) => Self::UnknownBodyError(UnknownBodyError::from_err(err)),
```

The status codes are set on each variant's definition:

- **LengthLimitError**: `#[status = PAYLOAD_TOO_LARGE]` (413)
- **UnknownBodyError**: `#[status = BAD_REQUEST]` (400)

Both use the body text `#[body = "Failed to buffer the request body"]`.

The `into_response` implementation for the composite enum is not included in the content, so I can't confirm how it dispatches to these variants.

**JsonRejection / JsonPayloadError:** The content does not include either type, so I can't report their status mapping.
````

## User, 2026-11-29T11:25:53.235Z

### Tool result

````
The latest released version shown is **axum 0.8.9**, released on **2026-04-14**.
````

## User, 2026-11-29T11:25:53.245Z

### Tool result

````
The provided content does not include any `impl` blocks or `fn` definitions for `TimeoutLayer` or `Timeout`. It contains only module documentation and a re-export line, `pub use service::{... Timeout, TimeoutLayer, ...};`, so I can't quote signatures from it.

- **Deprecations:** None. There are no `#[deprecated]` attributes in the content.
- **Status-code doc comments:** The only one is in the module docs, which say the request will be aborted and that "a `408 Request Timeout` response will be sent."
- **Usage example:** The doc example calls `TimeoutLayer::new(Duration::from_secs(30))`, which implies a `new` constructor taking a `Duration`. The example shows usage only, not the definition, so I can't confirm its exact signature.

To get the full signatures and any other doc comments, you would need the `service.rs` source file, where these types are defined.
````

## Model, 2026-11-29T11:25:56.225Z

## Model, 2026-11-29T11:25:56.770Z

### Tool call: WebFetch

````
{
  "url": "https://raw.githubusercontent.com/tower-rs/tower-http/tower-http-0.6.6/tower-http/src/timeout/service.rs",
  "prompt": "Quote exact signatures of every impl fn on TimeoutLayer (new, with_status_code, etc.) and any #[deprecated] attributes with note text. Quote exactly."
}
````

## Model, 2026-11-29T11:25:57.361Z

### Tool call: WebFetch

````
{
  "url": "https://raw.githubusercontent.com/tower-rs/tower-http/main/tower-http/CHANGELOG.md",
  "prompt": "Find every entry that mentions TimeoutLayer, with_status_code, or timeout status code (408 vs configurable), and the version heading each entry is under. Quote exactly with version numbers."
}
````

## Model, 2026-11-29T11:25:58.132Z

### Tool call: WebFetch

````
{
  "url": "https://raw.githubusercontent.com/tokio-rs/axum/axum-v0.8.9/axum/src/extract/rejection.rs",
  "prompt": "Find JsonRejection (and any JsonPayloadError variant) and how its status code is derived for a body-limit error (FailedToBufferBody). Quote the enum definition, the attributes/status annotations, and the match or from impl that maps a length limit error. Quote exactly."
}
````

## Model, 2026-11-29T11:25:58.676Z

### Tool call: WebFetch

````
{
  "url": "https://docs.rs/axum/0.8.9/axum/serve/index.html",
  "prompt": "List every public item and quote the signatures of serve, Serve, WithGracefulShutdown methods, and any mention of hyper, header read timeout, or connection builder configuration. State the version shown."
}
````

## User, 2026-11-29T11:25:59.662Z

### Tool result

````
The only inherent method on `TimeoutLayer` is `new`:

- `pub fn new(timeout: Duration) -> Self {`

`TimeoutLayer` also has one trait method, from `impl<S> Layer<S> for TimeoutLayer`:

- `fn layer(&self, inner: S) -> Self::Service {`

There is no `with_status_code` method in the content, and the content contains no `#[deprecated]` attributes.
````

## User, 2026-11-29T11:26:02.731Z

### Tool result

````
The page doesn't contain `JsonPayloadError`, `FailedToBufferBody`, or any match or `From` impl that maps a length-limit error, so I can't show how a body-limit status code is derived.

It does define `JsonRejection` as a composite enum:

```rust
pub enum JsonRejection {
        JsonDataError,
        JsonSyntaxError,
        MissingJsonContentType,
        BytesRejection,
    }
```

The enum is gated by `#[cfg(feature = "json")]` and `#[cfg_attr(docsrs, doc(cfg(feature = "json")))]`.

The status annotations on the variants it names are:

- `JsonDataError`: `#[status = UNPROCESSABLE_ENTITY]`
- `JsonSyntaxError`: `#[status = BAD_REQUEST]`
- `MissingJsonContentType`: `#[status = UNSUPPORTED_MEDIA_TYPE]`

`BytesRejection` has no definition on this page. It is presumably re-exported through `pub use axum_core::extract::rejection::*`, so any status mapping for a body-limit error would be defined in `axum_core`, not here.
````

## User, 2026-11-29T11:26:02.843Z

### Tool result

````
**Version:** axum 0.8.9 (the page header shows "axum-0.8.9" and "axum 0.8.9").

**Public items in `axum::serve`:**

- **Structs:** `IncomingStream`, `Serve`, `TapIo`, `WithGracefulShutdown`
- **Traits:** `Listener`, `ListenerExt`
- **Functions:** `serve`

**Signatures and methods:** The content doesn't include them. It lists the item names with one-line descriptions, but no method signatures for `serve`, `Serve`, or `WithGracefulShutdown`.

**Hyper, header read timeout, and connection builder configuration:** None of these are mentioned. The only related detail is that the module is "Available on crate feature `tokio` and (crate features `http1` or `http2`) only."
````

## User, 2026-11-29T11:26:03.086Z

### Tool result

````
Two entries, both under **0.6.7**:

1. **Added:** "`TimeoutLayer::with_status_code(status)` to define the status code returned when timeout is reached." ([#599])

2. **Deprecated:** "`TimeoutLayer::new()` should be replaced with `TimeoutLayer::with_status_code()`." and "(Previously was `StatusCode::REQUEST_TIMEOUT`)" ([#599])

The deprecation entry is the only one that addresses the timeout status code. It says the previous fixed default was `StatusCode::REQUEST_TIMEOUT` (408), and that `with_status_code()` replaces it, making the code configurable.
````

## Model, 2026-11-29T11:26:06.168Z

## Model, 2026-11-29T11:26:06.660Z

### Tool call: WebFetch

````
{
  "url": "https://docs.rs/tower-http/0.6.7/tower_http/timeout/struct.TimeoutLayer.html",
  "prompt": "List every constructor with full signature and documentation, including with_status_code(status) and whether new is marked deprecated. Quote exactly. State the version shown."
}
````

## Model, 2026-11-29T11:26:07.245Z

### Tool call: WebFetch

````
{
  "url": "https://docs.rs/axum-core/latest/axum_core/extract/rejection/enum.FailedToBufferBody.html",
  "prompt": "Quote the variants of FailedToBufferBody and each variant's status code and body text. Also quote the From/from_err docs if present. State the axum-core version shown."
}
````

## Model, 2026-11-29T11:26:07.754Z

### Tool call: WebFetch

````
{
  "url": "https://docs.rs/crate/tower-http/0.6.8",
  "prompt": "State whether version 0.6.8 exists on this page and its release date; if the page shows a 'latest' pointer or a different version, state it."
}
````

## Model, 2026-11-29T11:26:08.101Z

### Tool call: WebFetch

````
{
  "url": "https://docs.rs/crate/hyper/latest",
  "prompt": "State the latest released hyper version shown on this page and its release date."
}
````

## Model, 2026-11-29T11:26:08.323Z

### Tool call: WebFetch

````
{
  "url": "https://docs.rs/crate/hyper-util/latest",
  "prompt": "State the latest released hyper-util version shown on this page and its release date."
}
````

## User, 2026-11-29T11:26:09.941Z

### Tool result

````
The latest released version shown on this page is **hyper-util 0.1.21**, released on **September 24, 2026**.
````

## User, 2026-11-29T11:26:09.963Z

### Tool result

````
The latest released version shown on the page is **hyper 1.13.0**, released on **2026-11-23**.
````

## User, 2026-11-29T11:26:10.670Z

### Tool result

````
Yes, version 0.6.8 appears on the page. The header reads "tower-http 0.6.8," and the Versions list shows it released on **2025-12-08**.

The page does not label any version as "latest." However, the Versions list includes newer releases above 0.6.8: 0.7.1 (2026-08-31), 0.7.0 (2026-06-15), 0.6.11 (2026-05-18), 0.6.10 (2026-05-06), and 0.6.9 (2026-05-05). So this page is the 0.6.8 documentation, and newer versions exist.
````

## User, 2026-11-29T11:26:10.930Z

### Tool result

````
The page shows two constructors, both in the `impl TimeoutLayer` block. Version shown: **tower-http-0.6.7** (the page notes that a newer version exists).

**1. `new`**
- Signature: `pub fn new(timeout: Duration) -> Self`
- Deprecated: **Yes**. The page says: "Deprecated since 0.6.7: Use `TimeoutLayer::with_status_code` instead"
- Documentation: "Creates a new `TimeoutLayer`." It adds: "By default, it will return a `408 Request Timeout` response if the request does not complete within the specified timeout. To customize the response status code, use the `with_status_code` method."

**2. `with_status_code`**
- Signature: `pub fn with_status_code(status_code: StatusCode, timeout: Duration) -> Self`
- Not deprecated.
- Documentation: "Creates a new `TimeoutLayer` with the specified status code for the timeout response."

Note that `with_status_code` takes two parameters, `status_code` and `timeout`, not just `status` as your request phrased it.
````

## User, 2026-11-29T11:26:10.997Z

### Tool result

````
**Version:** axum-core 0.5.6

**Variants of `FailedToBufferBody`:**
- `LengthLimitError(LengthLimitError)`
- `UnknownBodyError(UnknownBodyError)`

**Status codes and body text:** The page does not list them. It documents two methods, `body_text(&self) -> String` and `status(&self) -> StatusCode`, which return these values, but it doesn't show what they return for each variant.

**From docs:** The page has `From<LengthLimitError>`, `From<UnknownBodyError>`, and `From<FailedToBufferBody>` impls for `BytesRejection` and `StringRejection`. Each has the same doc text: "Converts to this type from the input type." There is no `from_err` method on this page.
````

## Model, 2026-11-29T11:26:13.716Z

## Model, 2026-11-29T11:26:14.660Z

### Tool call: WebFetch

````
{
  "url": "https://raw.githubusercontent.com/tokio-rs/axum/axum-core-v0.5.6/axum-core/src/extract/rejection.rs",
  "prompt": "Find the FailedToBufferBody definition and its status() / into_response mapping: which status is returned for LengthLimitError vs UnknownBodyError. Quote the #[status] attributes exactly, and the BytesRejection definition, and whether BytesRejection's status/body is delegated to FailedToBufferBody. Quote exactly."
}
````

## Model, 2026-11-29T11:26:15.421Z

### Tool call: WebFetch

````
{
  "url": "https://raw.githubusercontent.com/tokio-rs/axum/axum-v0.8.9/axum/src/json.rs",
  "prompt": "Find the JsonRejection enum definition including variants that wrap BytesRejection or JsonPayloadError (any #[from] or variant holding a body rejection), and the Json FromRequest impl showing how the body is read (Bytes::from_request). Quote exactly with the attributes."
}
````

## Model, 2026-11-29T11:26:15.841Z

### Tool call: WebFetch

````
{
  "url": "https://docs.rs/tower-http/0.6.11/tower_http/timeout/struct.TimeoutLayer.html",
  "prompt": "List constructors with full signature and deprecation notes for TimeoutLayer. Quote exactly. State version shown."
}
````

## Model, 2026-11-29T11:26:16.320Z

### Tool call: WebFetch

````
{
  "url": "https://raw.githubusercontent.com/tower-rs/tower-http/tower-http-0.6.11/tower-http/Cargo.toml",
  "prompt": "Quote the [features] section lines for request-id, limit, timeout, and the uuid dependency line exactly. State the package version field."
}
````

## User, 2026-11-29T11:26:18.250Z

### Tool result

````
**Features section:**
- `request-id = ["uuid"]`
- `limit = ["dep:http-body", "dep:http-body-util"]`
- `timeout = ["dep:http-body", "dep:tokio", "tokio?/time"]`

**Dependency line:**
- `uuid = { version = "1.0", features = ["v4"], optional = true }`

**Package version:** `version = "0.6.11"`
````

## User, 2026-11-29T11:26:18.670Z

### Tool result

````
The `JsonRejection` enum definition isn't in the content you provided. The file imports it from the `rejection` module (`use crate::extract::{rejection::*, ...}`), but that module isn't included, so I can't quote its variants or any `#[from]` attributes.

The `FromRequest` impl for `Json<T>` shows how the body is read:

```rust
async fn from_request(req: Request, state: &S) -> Result<Self, Self::Rejection> {
    if !json_content_type(req.headers()) {
        return Err(MissingJsonContentType.into());
    }

    let bytes = Bytes::from_request(req, state).await?;
    Self::from_bytes(&bytes)
}
```

The `?` after `Bytes::from_request` converts any body-reading error into `JsonRejection`. That conversion would come from a `From` impl in the rejection module, which isn't shown. The `OptionalFromRequest` impl reads the body the same way, with `Bytes::from_request(req, state).await?`.
````

## User, 2026-11-29T11:26:19.723Z

### Tool result

````
**FailedToBufferBody** is a `composite_rejection!` enum with two variants: `LengthLimitError` and `UnknownBodyError`. Its `from_err` method sorts errors into them: a `http_body_util::LengthLimitError` becomes `LengthLimitError`, and anything else becomes `UnknownBodyError`.

**Status codes by variant:**
- `LengthLimitError`: `#[status = PAYLOAD_TOO_LARGE]`
- `UnknownBodyError`: `#[status = BAD_REQUEST]`

Both variants use `#[body = "Failed to buffer the request body"]`.

The excerpt does not include a `status()` or `into_response` method for `FailedToBufferBody`. The `composite_rejection!` macro that would generate that dispatch is not shown, so I can't confirm the exact mechanism.

**BytesRejection:**

```rust
composite_rejection! {
    /// Rejection used for [`Bytes`](bytes::Bytes).
    ///
    /// Contains one variant for each way the [`Bytes`](bytes::Bytes) extractor
    /// can fail.
    pub enum BytesRejection {
        FailedToBufferBody,
    }
}
```

`BytesRejection` has no `#[status]` or `#[body]` attributes of its own. Its only variant is `FailedToBufferBody`, so its status and body would come from that variant. The excerpt doesn't show the macro code that confirms this delegation.
````

## User, 2026-11-29T11:26:19.843Z

### Tool result

````
**TimeoutLayer constructors (tower-http 0.6.11, the version shown on the page)**

1. **`new`**
   - Signature: `pub fn new(timeout: Duration) -> Self`
   - Deprecation: marked deprecated since 0.6.7. The page says: "Use `TimeoutLayer::with_status_code` instead"
   - Default behavior: returns a `408 Request Timeout` response when a request doesn't finish within the timeout.

2. **`with_status_code`**
   - Signature: `pub fn with_status_code(status_code: StatusCode, timeout: Duration) -> Self`
   - Not deprecated. Creates a layer that uses the status code you specify for the timeout response.

The page is for 0.6.11, but its header notes that a newer version of the crate is available.
````

## Model, 2026-11-29T11:26:22.083Z

## Model, 2026-11-29T11:26:22.783Z

### Tool call: WebFetch

````
{
  "url": "https://raw.githubusercontent.com/tokio-rs/axum/axum-v0.8.9/axum/src/extract/rejection.rs",
  "prompt": "Find the JsonRejection composite_rejection definition and quote it exactly, including its variants (JsonDataError, JsonSyntaxError, MissingJsonContentType, BytesRejection or whatever wraps body errors) and any attributes. Also quote any status attribute on each variant."
}
````

## Model, 2026-11-29T11:26:23.461Z

### Tool call: WebFetch

````
{
  "url": "https://raw.githubusercontent.com/tokio-rs/axum/axum-core-v0.5.6/axum-core/src/macros.rs",
  "prompt": "Explain how composite_rejection! generates status_code / into_response: specifically, for a variant that wraps another rejection type (not a #[status] variant), is the status delegated to the inner rejection's status()? Quote the relevant generated match arms exactly."
}
````

## User, 2026-11-29T11:26:27.782Z

### Tool result

````
Yes. In `composite_rejection!`, a variant's `status()` is delegated to the wrapped rejection's own `status()`. The macro doesn't map statuses itself. The `status()` method is generated as:

```rust
Self::$variant(inner) => inner.status(),
```

`body_text()` follows the same pattern:

```rust
Self::$variant(inner) => inner.body_text(),
```

`into_response()` also delegates, so the composite never calls `status()` directly:

```rust
Self::$variant(inner) => inner.into_response(),
```

The inner type supplies the actual status. For a type defined with `__define_rejection!`, `status()` returns `http::StatusCode::$status` from its `#[status = ...]` attribute. Its `into_response()` then builds the response with that status and logs the rejection. The composite only forwards the call.
````

## User, 2026-11-29T11:26:29.974Z

### Tool result

````
**JsonRejection definition** (quoted in segments to stay under the 125-character limit):

Attributes:
- `#[cfg(feature = "json")]`
- `#[cfg_attr(docsrs, doc(cfg(feature = "json")))]`

Declaration:
- `composite_rejection! {`
- `pub enum JsonRejection {`

Doc comments:
- `/// Rejection used for [`Json`](super::Json).`
- `/// Contains one variant for each way the [`Json`](super::Json) extractor`
- `/// can fail.`

Variants:
- `JsonDataError,`
- `JsonSyntaxError,`
- `MissingJsonContentType,`
- `BytesRejection,`

**Status attributes on each variant** (set in their own `define_rejection!` blocks):
- JsonDataError: `#[status = UNPROCESSABLE_ENTITY]`
- JsonSyntaxError: `#[status = BAD_REQUEST]`
- MissingJsonContentType: `#[status = UNSUPPORTED_MEDIA_TYPE]`
- BytesRejection: not shown. It comes from the wildcard re-export `pub use axum_core::extract::rejection::*;`, so its status isn't in this content.
````

## Model, 2026-11-29T11:26:33.678Z

## Model, 2026-11-29T11:26:34.192Z

### Tool call: WebFetch

````
{
  "url": "https://docs.rs/axum/0.8.9/axum/extract/enum.JsonRejection.html",
  "prompt": "List the variants of JsonRejection, the status code documented for each, and whether there is a From<BytesRejection> implementation for JsonRejection. Quote exactly. State the version shown."
}
````

## User, 2026-11-29T11:26:34.354Z

### Tool result

````
The server returned HTTP 404 Not Found.

The response body was not retrieved. If this URL requires authentication, use an authenticated tool (e.g. `gh` for GitHub, or an MCP-provided fetch tool) instead of WebFetch.
````

## Model, 2026-11-29T11:26:34.622Z

### Tool call: WebFetch

````
{
  "url": "https://docs.rs/hyper/latest/hyper/server/conn/http1/struct.Builder.html",
  "prompt": "Quote the header_read_timeout signature and documentation, the timer method documentation, and the panic condition. State the hyper version shown."
}
````

## User, 2026-11-29T11:26:39.650Z

### Tool result

````
**Hyper version:** 1.13.0

**`header_read_timeout` signature:**

```rust
pub fn header_read_timeout(
    &mut self,
    read_timeout: impl Into<Option<Duration>>,
) -> &mut Self
```

**`header_read_timeout` documentation:**

"Set a timeout for reading client request headers." If a client does not transmit the entire header within this time, the connection is closed.

**`timer` method documentation:**

"Set the timer used in background tasks."

**Panic condition (from `serve_connection`):**

"If a timeout option has been configured, but a `timer` has not been provided, calling `serve_connection` will panic."
````

## Model, 2026-11-29T11:26:43.869Z

## Model, 2026-11-29T11:26:44.347Z

### Tool call: WebFetch

````
{
  "url": "https://docs.rs/hyper-util/latest/hyper_util/server/conn/auto/struct.Connection.html",
  "prompt": "Does auto::Connection implement hyper_util::server::graceful::GracefulConnection? Quote the trait implementation line(s) exactly, and the feature requirements shown. State the version shown."
}
````

## User, 2026-11-29T11:26:47.156Z

### Tool result

````
Yes. The page shows an implementation of `GracefulConnection` for `Connection`:

> "impl<I, B, S, E> GracefulConnection for Connection<'_, I, S, E>"

The feature requirement is stated as:

> "Available on crate features `server-auto` and `server-graceful` only."

The page shows version **hyper-util-0.1.21**.
````

## Model, 2026-11-29T11:26:58.731Z

## Model, 2026-11-29T11:27:11.508Z

**Answers by number.** Versions read: axum 0.8.4 and 0.8.9 (docs.rs and the axum repo), hyper 1.6.0 and 1.13.0 (latest), hyper-util 0.1.21, tower-http 0.6.6, 0.6.7, 0.6.8 and 0.6.11, axum-core 0.5.6. Note on versions: docs.rs/crate/tower-http/latest reports **tower-http 0.7.1** as latest, so the 0.6 line is not the newest release. The 0.6 line tops out at 0.6.11 per the version list on https://docs.rs/crate/tower-http/0.6.8.

**1. No.** `axum::serve` and what it returns expose no HTTP/1 header read timeout.
- Public items of `axum::serve` in 0.8.9: `Serve`, `WithGracefulShutdown`, `IncomingStream`, `TapIo`, `Listener`, `ListenerExt`, `serve`. Source: https://docs.rs/axum/0.8.9/axum/serve/index.html
- `axum/src/serve/mod.rs` at tag `axum-v0.8.4` has only `serve()`, `Serve::with_graceful_shutdown`, `Serve::local_addr`, and `WithGracefulShutdown::local_addr` as public methods. `serve()` doc: "This method of running a service is intentionally simple and doesn't support any configuration. Use hyper or hyper-util if you need configuration." Source: https://raw.githubusercontent.com/tokio-rs/axum/axum-v0.8.4/axum/src/serve/mod.rs
- The builder is created internally as `hyper_util::server::conn::auto::Builder::new(TokioExecutor::new())` with no configuration hook (same file).
- Not verified: `Listener` and `ListenerExt` method bodies were not read in full. The 0.8.4 source file re-exports them from a submodule I did not open.

**2. The documented route is hyper-util's connection builder.**
- Items: `hyper_util::server::conn::auto::Builder` (`new(TokioExecutor::new())`, then `.http1()`, which returns `Http1Builder`). On `Http1Builder` (hyper-util 0.1.21): `timer<M: Timer + Send + Sync + 'static>(&mut self, timer)` and `header_read_timeout(&mut self, impl Into<Option<Duration>>)`. Source: https://docs.rs/hyper-util/latest/hyper_util/server/conn/auto/struct.Http1Builder.html
- `header_read_timeout` doc: connection closed if the header is not fully sent in time; "Requires a Timer set by Builder::timer to take effect. Panics if header_read_timeout is configured without a Timer." Default 30 s. Also in hyper 1.13.0: "If a timeout option has been configured, but a `timer` has not been provided, calling `serve_connection` will panic." Source: https://docs.rs/hyper/latest/hyper/server/conn/http1/struct.Builder.html (same text on the hyper-util page).
- Timer: `hyper_util::rt::tokio::TokioTimer`, which implements `hyper::rt::Timer`. Feature `tokio`. Source: https://docs.rs/hyper-util/latest/hyper_util/rt/tokio/struct.TokioTimer.html. I did not verify its constructor form.
- Graceful shutdown: `hyper_util::server::graceful::GracefulShutdown` with `new()`, `watch(conn)`, `shutdown(self)` (async, resolves when watched connections finish), `count()`. Features: `server-graceful` or `server`. Source: https://docs.rs/hyper-util/latest/hyper_util/server/graceful/struct.GracefulShutdown.html
- `auto::Connection` implements `GracefulConnection` (features `server-auto` and `server-graceful`). Source: https://docs.rs/hyper-util/latest/hyper_util/server/conn/auto/struct.Connection.html. Not verified for `hyper::server::conn::http1::Builder`.
- Bridging the Router: `hyper_util::service::TowerToHyperService`, imported in `axum/src/serve/mod.rs` (0.8.4). Its feature was not verified.
- Feature flags (hyper-util): `tokio`, `server-auto`, `http1`, plus `server-graceful` for `GracefulShutdown`. The example's Cargo.toml uses `hyper-util = { version = "0.1", features = ["tokio", "server-auto", "http1"] }`. Source: https://raw.githubusercontent.com/tokio-rs/axum/main/examples/serve-with-hyper/Cargo.toml (main branch, not a tagged version). The docs state `server` is required for the auto builder. I did not reconcile `server` against `server-auto`.
- Official example: `examples/serve-with-hyper` in the axum repo (main branch) builds `server::conn::auto::Builder::new(TokioExecutor::new()).serve_connection_with_upgrades(socket, hyper_service)`. It does not use `TokioTimer`, `header_read_timeout`, or `GracefulShutdown`. Source: https://raw.githubusercontent.com/tokio-rs/axum/main/examples/serve-with-hyper/src/main.rs. So no official example covers the timeout plus graceful combination; the combination above is assembled from the docs.

**3. tower-http.**
- Timeout with a chosen status: `tower_http::timeout::TimeoutLayer::with_status_code(status_code: StatusCode, timeout: Duration)`, added in **0.6.7**. `TimeoutLayer::new(timeout)` is deprecated since 0.6.7 and defaults to 408 Request Timeout. Sources: https://docs.rs/tower-http/0.6.7/tower_http/timeout/struct.TimeoutLayer.html and https://raw.githubusercontent.com/tower-rs/tower-http/main/tower-http/CHANGELOG.md (entry #599, under 0.6.7). Feature flag: `timeout` (https://docs.rs/tower-http/0.6.6/tower_http/timeout/index.html). Use 0.6.7 or later for `with_status_code`.
- Request IDs: `tower_http::request_id::{SetRequestIdLayer, PropagateRequestIdLayer, MakeRequestUuid, MakeRequestId}`. `SetRequestIdLayer::new(header_name, make_request_id)`, `PropagateRequestIdLayer::new(header_name)`, `MakeRequestUuid` is a unit struct (`#[derive(Clone, Copy, Default)]`). Source: https://raw.githubusercontent.com/tower-rs/tower-http/tower-http-0.6.6/tower-http/src/request_id.rs
- Keeping an incoming value: **yes**, `SetRequestId` keeps it. `SetRequestId::call` does `if let Some(request_id) = req.headers().get(&self.header_name)` before generating (same file). Module doc: "`SetRequestId` and `PropagateRequestId` wont override request ids if its already present."
- Features: the whole `request_id` module is gated by `request-id` (https://docs.rs/tower-http/0.6.6/tower_http/request_id/index.html). In 0.6.11 `Cargo.toml`, `request-id = ["uuid"]` and `uuid = { version = "1.0", features = ["v4"], optional = true }`, so `MakeRequestUuid` needs `request-id` (https://raw.githubusercontent.com/tower-rs/tower-http/tower-http-0.6.11/tower-http/Cargo.toml). Source for the 0.6.11 line: same file.

**4. Body limits.**
- `DefaultBodyLimit` (axum 0.8.4): "by default, not accept bodies larger than 2MB"; it applies to `Bytes` and to extractors built on it, including `Json`. `max(usize)` replaces the default, `disable()` removes it. It does not apply if an extractor reads the body directly via `poll_frame`. Source: https://docs.rs/axum/0.8.4/axum/extract/struct.DefaultBodyLimit.html
- Status with `Json` over the limit: **413 Payload Too Large**, through this chain:
  - `Json::from_request` runs `Bytes::from_request(req, state).await?` (https://raw.githubusercontent.com/tokio-rs/axum/axum-v0.8.9/axum/src/json.rs).
  - `BytesRejection` wraps `FailedToBufferBody`. `FailedToBufferBody::LengthLimitError` has `#[status = PAYLOAD_TOO_LARGE]` with body "Failed to buffer the request body", and `UnknownBodyError` is 400 (https://raw.githubusercontent.com/tokio-rs/axum/axum-core-v0.5.6/axum-core/src/extract/rejection.rs).
  - `composite_rejection!` delegates `status()` to the inner rejection (https://raw.githubusercontent.com/tokio-rs/axum/axum-core-v0.5.6/axum-core/src/macros.rs).
  - Inferred, not verified: the `?` converts `BytesRejection` into `JsonRejection`. The `JsonRejection` docs page returned 404 for 0.8.9, and I did not check the generated `From` impl.
- `tower_http::limit::RequestBodyLimitLayer` (feature `limit`): module doc says it intercepts requests whose `Content-Length` header exceeds the limit and "return an immediate error response before reading any of the body," converting them to 413 Payload Too Large. Source: https://docs.rs/tower-http/0.6.6/tower_http/limit/index.html. **Docs only.** I read the summarized docs page, not `tower-http/src/limit/` source, and I did not confirm the status code in the source.
- Not verified: whether axum's `DefaultBodyLimit` checks `Content-Length` before reading. It is enforced during body reading, and I have no source for a pre-read check. Use `RequestBodyLimitLayer` if you need the early rejection.

**Could not settle:** the `JsonRejection` `From<BytesRejection>` impl; whether `hyper::server::conn::http1::Builder` with `GracefulShutdown` works the same way as the auto builder; the exact hyper-util feature name for the auto builder (`server` vs `server-auto`).
