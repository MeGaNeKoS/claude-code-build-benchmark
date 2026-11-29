use std::sync::Arc;
use std::time::Duration;

use tokio::task::JoinHandle;
use tokio::time::{MissedTickBehavior, interval};
use tracing::{debug, error, info};

use crate::services::tickets::service::TicketService;
use crate::services::tickets::store::TicketStoreError;

pub const CLOSE_INTERVAL: Duration = Duration::from_secs(60);

pub fn spawn_close_job(tickets: Arc<TicketService>) -> JoinHandle<()> {
    tokio::spawn(run_close_job(tickets))
}

async fn run_close_job(tickets: Arc<TicketService>) {
    let mut ticks = interval(CLOSE_INTERVAL);
    ticks.set_missed_tick_behavior(MissedTickBehavior::Delay);
    loop {
        ticks.tick().await;
        log_pass(tickets.close_expired_tickets().await);
    }
}

fn log_pass(outcome: Result<u32, TicketStoreError>) {
    match outcome {
        Ok(0) => debug!("close pass found no expired tickets"),
        Ok(closed) => info!(closed, "close pass closed tickets"),
        Err(cause) => error!(%cause, "close pass failed"),
    }
}
