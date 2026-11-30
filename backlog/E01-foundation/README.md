# E01 Foundation

An operator starts one binary from environment config, and it serves JSON over HTTP from one SQLite file.

The service is a single Rust crate: axum on tokio for HTTP, SQLx over SQLite with embedded migrations for storage, and one problem+json formatter at the HTTP boundary for every error response.
