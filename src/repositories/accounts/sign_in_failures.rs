use std::collections::HashMap;
use std::sync::{Mutex, MutexGuard};

use time::OffsetDateTime;
use tracing::error;

use crate::services::accounts::email::Email;
use crate::services::accounts::sign_in_lockout::{FAILURE_WINDOW, SignInFailures};

const MAX_TRACKED_EMAILS: usize = 10_000;

#[derive(Default)]
pub struct InMemorySignInFailures {
    failures: Mutex<HashMap<String, Vec<OffsetDateTime>>>,
}

impl InMemorySignInFailures {
    pub fn new() -> Self {
        Self::default()
    }

    fn locked(&self) -> MutexGuard<'_, HashMap<String, Vec<OffsetDateTime>>> {
        self.failures.lock().unwrap_or_else(|poisoned| {
            error!("sign in failure record was poisoned, recovering its contents");
            poisoned.into_inner()
        })
    }
}

impl SignInFailures for InMemorySignInFailures {
    fn failures_since(&self, email: &Email, since: OffsetDateTime) -> Vec<OffsetDateTime> {
        self.locked()
            .get(email.as_str())
            .map(|failures| {
                failures
                    .iter()
                    .copied()
                    .filter(|failed_at| *failed_at > since)
                    .collect()
            })
            .unwrap_or_default()
    }

    fn record_failure(&self, email: &Email, at: OffsetDateTime) {
        let window_start = at - FAILURE_WINDOW;
        let mut failures = self.locked();
        if failures.len() > MAX_TRACKED_EMAILS {
            failures.retain(|_, recent| {
                recent.retain(|failed_at| *failed_at > window_start);
                !recent.is_empty()
            });
        }
        let entry = failures.entry(email.as_str().to_owned()).or_default();
        entry.retain(|failed_at| *failed_at > window_start);
        entry.push(at);
    }
}
