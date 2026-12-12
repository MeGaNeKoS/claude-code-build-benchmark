use std::{error::Error, future::IntoFuture, io, sync::Arc, time::Duration};

use axum::Router;
use tokio::{net::TcpListener, sync::oneshot, time::Instant};

use crate::{
    infrastructure::{config, credentials::ArgonCredentials, sqlite},
    pkg::clock::SystemClock,
    repositories::{accounts::SqliteAccountRepository, tickets::SqliteTicketRepository},
    server::rest::{self, ReadyProbeFuture},
    services::{accounts::AccountsService, tickets::TicketsService},
};

const SHUTDOWN_DRAIN_TIMEOUT: Duration = Duration::from_secs(15);

pub async fn run() -> Result<(), Box<dyn std::error::Error + Send + Sync>> {
    initialize_logging()?;
    if let Err(error) = start().await {
        tracing::error!(error = ?error, "service startup or runtime failed");
        return Err(error);
    }
    Ok(())
}

fn initialize_logging() -> Result<(), Box<dyn Error + Send + Sync>> {
    tracing_subscriber::fmt()
        .with_max_level(tracing::Level::INFO)
        .try_init()?;
    Ok(())
}

async fn start() -> Result<(), Box<dyn Error + Send + Sync>> {
    let settings = config::load()?;
    if settings.agent_credentials.email.is_empty() {
        return Err(Box::new(config::ConfigError::EmptyEnvironment(
            "TICKET_DESK_AGENT_EMAIL",
        )));
    }
    if settings.agent_credentials.password.is_empty() {
        return Err(Box::new(config::ConfigError::EmptyEnvironment(
            "TICKET_DESK_AGENT_PASSWORD_FILE",
        )));
    }
    let config::Settings {
        database_path,
        bind_address,
        agent_credentials,
    } = settings;
    let pool = sqlite::open_pool(&database_path).await?;
    let sqlite_version = sqlite::verify_runtime_version(&pool).await?;
    tracing::info!(sqlite_version, "SQLite runtime is ready");
    sqlite::migrate(&pool).await?;
    tracing::info!("database migrations are ready");
    let credentials = ArgonCredentials::new().await?;
    let repository = Arc::new(SqliteAccountRepository::new(pool.clone()));
    let clock = Arc::new(SystemClock);
    let accounts = AccountsService::new(repository, credentials, clock.clone());
    let tickets_repository = Arc::new(SqliteTicketRepository::new(pool.clone()));
    let tickets = TicketsService::new(tickets_repository, clock);
    let agent_id = accounts
        .reconcile_agent(agent_credentials.email, agent_credentials.password)
        .await?;
    tracing::info!(account_id = %agent_id.as_uuid(), "configured agent is ready");
    let listener = TcpListener::bind(bind_address).await?;
    tracing::info!(bind_address = %bind_address, "HTTP listener is ready");
    let probe_pool = pool.clone();
    let ready_probe = move || -> ReadyProbeFuture {
        let pool = probe_pool.clone();
        Box::pin(async move {
            sqlite::probe(&pool)
                .await
                .map_err(|error| error.to_string())
        })
    };
    serve_until_shutdown(listener, rest::router(ready_probe, accounts, tickets), pool).await
}

async fn serve_until_shutdown(
    listener: TcpListener,
    application: Router,
    pool: sqlx::SqlitePool,
) -> Result<(), Box<dyn Error + Send + Sync>> {
    let (shutdown_sender, shutdown_receiver) = oneshot::channel();
    let server = axum::serve(listener, application)
        .with_graceful_shutdown(async move {
            let _ = shutdown_receiver.await;
        })
        .into_future();
    tokio::pin!(server);
    tokio::select! {
        server_result = &mut server => {
            server_result?;
            pool.close().await;
            Ok(())
        }
        signal_result = wait_for_shutdown_signal() => {
            signal_result?;
            tracing::info!("shutdown signal received");
            let shutdown_deadline = Instant::now() + SHUTDOWN_DRAIN_TIMEOUT;
            let _ = shutdown_sender.send(());
            match tokio::time::timeout_at(shutdown_deadline, &mut server).await {
                Ok(server_result) => server_result?,
                Err(_) => tracing::warn!("shutdown drain deadline reached"),
            }
            match tokio::time::timeout_at(shutdown_deadline, pool.close()).await {
                Ok(()) => tracing::info!("SQLite pool closed"),
                Err(_) => tracing::warn!("SQLite pool close deadline reached"),
            }
            Ok(())
        }
    }
}

async fn wait_for_shutdown_signal() -> io::Result<()> {
    #[cfg(windows)]
    {
        let mut ctrl_break = tokio::signal::windows::ctrl_break()?;
        tokio::select! {
            result = tokio::signal::ctrl_c() => result,
            result = ctrl_break.recv() => match result {
                Some(()) => Ok(()),
                None => Err(io::Error::other("Ctrl+Break signal stream closed")),
            }
        }
    }
    #[cfg(unix)]
    {
        let mut terminate =
            tokio::signal::unix::signal(tokio::signal::unix::SignalKind::terminate())?;
        tokio::select! {
            result = tokio::signal::ctrl_c() => result,
            result = terminate.recv() => match result {
                Some(()) => Ok(()),
                None => Err(io::Error::other("terminate signal stream closed")),
            }
        }
    }
    #[cfg(not(any(windows, unix)))]
    {
        tokio::signal::ctrl_c().await
    }
}
