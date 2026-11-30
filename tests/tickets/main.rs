#[path = "../harness/mod.rs"]
#[allow(
    dead_code,
    reason = "each test target compiles the whole shared harness"
)]
mod harness;
mod open_ticket_negative;
mod open_ticket_positive;
mod ticket_visibility_negative;
mod ticket_visibility_positive;
