use time::{Duration, OffsetDateTime};

use super::email::Email;

const MAX_FAILED_SIGN_INS: usize = 5;
pub const FAILURE_WINDOW: Duration = Duration::minutes(15);

pub trait SignInFailures: Send + Sync {
    fn failures_since(&self, email: &Email, since: OffsetDateTime) -> Vec<OffsetDateTime>;
    fn record_failure(&self, email: &Email, at: OffsetDateTime);
}

pub fn retry_after(
    recent_failures: &[OffsetDateTime],
    now: OffsetDateTime,
) -> Option<std::time::Duration> {
    let window_start = now - FAILURE_WINDOW;
    let mut in_window: Vec<OffsetDateTime> = recent_failures
        .iter()
        .copied()
        .filter(|failed_at| *failed_at > window_start && *failed_at <= now)
        .collect();
    if in_window.len() < MAX_FAILED_SIGN_INS {
        return None;
    }
    in_window.sort();
    let earliest_of_latest = in_window[in_window.len() - MAX_FAILED_SIGN_INS];
    let remaining = earliest_of_latest + FAILURE_WINDOW - now;
    Some(whole_seconds_rounded_up(remaining))
}

fn whole_seconds_rounded_up(remaining: Duration) -> std::time::Duration {
    let rounding = i64::from(remaining.subsec_nanoseconds() > 0);
    let seconds = u64::try_from(remaining.whole_seconds() + rounding)
        .expect("a locked email has a positive time until unlock");
    std::time::Duration::from_secs(seconds)
}
