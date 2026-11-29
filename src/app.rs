use std::future::{Future, pending};
use std::net::SocketAddr;
use std::sync::Arc;
use std::time::Duration;

use axum::Router;
use hyper_util::rt::{TokioExecutor, TokioIo, TokioTimer};
use hyper_util::server::conn::auto;
use hyper_util::server::graceful::GracefulShutdown;
use hyper_util::service::TowerToHyperService;
use sqlx::SqlitePool;
use tokio::net::{TcpListener, TcpStream};
use tokio::task::JoinSet;
use tokio::time::sleep;

use crate::infrastructure::config::{self, ConfigError, Settings};
use crate::infrastructure::database::{self, DatabaseError};
use crate::infrastructure::telemetry::{self, TelemetryError};
use crate::pkg::clock::SystemClock;
use crate::pkg::password::PasswordHasher;
use crate::repositories::accounts::SqliteAccountStore;
use crate::repositories::accounts::sign_in_failures::InMemorySignInFailures;
use crate::server::rest::{self, RestState};
use crate::services::accounts::service::{AccountDependencies, AccountService};

const HEADER_READ_TIMEOUT: Duration = Duration::from_secs(10);
const SHUTDOWN_GRACE: Duration = Duration::from_secs(20);

#[derive(Debug, thiserror::Error)]
pub enum StartupError {
    #[error(transparent)]
    Config(#[from] ConfigError),
    #[error("RUST_LOG: {0}")]
    LogFilter(#[from] TelemetryError),
    #[error(transparent)]
    Database(#[from] DatabaseError),
    #[error("cannot bind {address}: {source}")]
    Bind {
        address: SocketAddr,
        #[source]
        source: std::io::Error,
    },
}

pub async fn run() -> Result<(), StartupError> {
    let settings = config::load_settings()?;
    telemetry::install_json_logs(&settings.log_filter)?;
    let pool = database::open_database(&settings.database_path).await?;
    let outcome = serve(&pool, &settings).await;
    pool.close().await;
    outcome
}

async fn serve(pool: &SqlitePool, settings: &Settings) -> Result<(), StartupError> {
    database::apply_migrations(pool).await?;
    let listener = TcpListener::bind(settings.bind_address)
        .await
        .map_err(|source| StartupError::Bind {
            address: settings.bind_address,
            source,
        })?;
    let accounts = Arc::new(AccountService::new(AccountDependencies {
        store: Arc::new(SqliteAccountStore::new(pool.clone())),
        failures: Arc::new(InMemorySignInFailures::new()),
        hasher: PasswordHasher::new(),
        clock: Arc::new(SystemClock),
    }));
    let router = rest::build_router(rest::v1_routes(RestState { accounts }));
    serve_until_shutdown(listener, router, shutdown_requested()).await;
    Ok(())
}

pub async fn serve_until_shutdown(
    listener: TcpListener,
    router: Router,
    shutdown: impl Future<Output = ()>,
) {
    let graceful = GracefulShutdown::new();
    let builder = Arc::new(connection_builder());
    let mut connections = JoinSet::new();
    tokio::pin!(shutdown);
    loop {
        tokio::select! {
            () = &mut shutdown => break,
            accepted = listener.accept() => match accepted {
                Ok((stream, _peer)) => {
                    spawn_connection(&mut connections, &graceful, &builder, stream, router.clone());
                }
                Err(error) => tracing::warn!(%error, "accepting a connection failed"),
            },
        }
        reap_finished_connections(&mut connections);
    }
    drop(listener);
    drain_connections(graceful, connections).await;
}

fn connection_builder() -> auto::Builder<TokioExecutor> {
    let mut builder = auto::Builder::new(TokioExecutor::new()).http1_only();
    builder
        .http1()
        .timer(TokioTimer::new())
        .header_read_timeout(HEADER_READ_TIMEOUT);
    builder
}

fn spawn_connection(
    connections: &mut JoinSet<()>,
    graceful: &GracefulShutdown,
    builder: &Arc<auto::Builder<TokioExecutor>>,
    stream: TcpStream,
    router: Router,
) {
    let watcher = graceful.watcher();
    let builder = Arc::clone(builder);
    connections.spawn(async move {
        let connection =
            builder.serve_connection(TokioIo::new(stream), TowerToHyperService::new(router));
        if let Err(error) = watcher.watch(connection).await {
            tracing::debug!(%error, "connection ended with an error");
        }
    });
}

fn reap_finished_connections(connections: &mut JoinSet<()>) {
    while let Some(joined) = connections.try_join_next() {
        if let Err(error) = joined {
            tracing::error!(%error, "connection task failed");
        }
    }
}

async fn drain_connections(graceful: GracefulShutdown, mut connections: JoinSet<()>) {
    reap_finished_connections(&mut connections);
    let drained = graceful.shutdown();
    tokio::select! {
        () = drained => {}
        () = sleep(SHUTDOWN_GRACE) => {
            reap_finished_connections(&mut connections);
            tracing::warn!(cut = connections.len(), "shutdown grace elapsed, cutting open connections");
            connections.abort_all();
        }
    }
}

pub async fn shutdown_requested() {
    tokio::select! {
        () = ctrl_c_requested() => {}
        () = terminate_requested() => {}
    }
}

async fn ctrl_c_requested() {
    if let Err(error) = tokio::signal::ctrl_c().await {
        tracing::error!(%error, "cannot listen for Ctrl+C");
        pending::<()>().await;
    }
}

#[cfg(unix)]
async fn terminate_requested() {
    use tokio::signal::unix::{SignalKind, signal};
    match signal(SignalKind::terminate()) {
        Ok(mut terminate) => {
            terminate.recv().await;
        }
        Err(error) => {
            tracing::error!(%error, "cannot listen for SIGTERM");
            pending::<()>().await;
        }
    }
}

#[cfg(not(unix))]
async fn terminate_requested() {
    pending::<()>().await;
}
