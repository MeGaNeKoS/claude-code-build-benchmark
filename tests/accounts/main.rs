mod agent_provisioning_negative;
mod agent_provisioning_positive;
mod authentication_negative;
mod authentication_positive;
#[path = "../harness/mod.rs"]
#[allow(
    dead_code,
    reason = "each test target compiles the whole shared harness"
)]
mod harness;
mod sign_in_negative;
mod sign_in_positive;
mod sign_up_negative;
mod sign_up_positive;
mod support;
