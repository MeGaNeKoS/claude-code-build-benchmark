#[path = "../harness/mod.rs"]
#[allow(
    dead_code,
    reason = "each test target compiles the whole shared harness"
)]
mod harness;
mod comments_negative;
mod comments_positive;
mod concurrent_changes_negative;
mod concurrent_changes_positive;
mod lifecycle_negative;
mod lifecycle_positive;
mod open_ticket_negative;
mod open_ticket_positive;
mod ticket_visibility_negative;
mod ticket_visibility_positive;
mod ticket_window_negative;
mod ticket_window_positive;
mod window_setup;
