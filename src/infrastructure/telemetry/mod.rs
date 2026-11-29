use tracing_subscriber::filter::{EnvFilter, ParseError};

type InstallError = Box<dyn std::error::Error + Send + Sync>;

#[derive(Debug, thiserror::Error)]
pub enum TelemetryError {
    #[error(transparent)]
    InvalidFilter(ParseError),
    #[error("cannot install the log subscriber: {0}")]
    Install(InstallError),
}

pub fn install_json_logs(filter: &str) -> Result<(), TelemetryError> {
    let env_filter = EnvFilter::try_new(filter).map_err(TelemetryError::InvalidFilter)?;
    tracing_subscriber::fmt()
        .json()
        .with_env_filter(env_filter)
        .try_init()
        .map_err(TelemetryError::Install)
}
