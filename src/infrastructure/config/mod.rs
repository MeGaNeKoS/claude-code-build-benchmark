use std::env::{self, VarError};
use std::fmt;
use std::net::{Ipv4Addr, SocketAddr, SocketAddrV4};
use std::path::PathBuf;

pub const BIND_VARIABLE: &str = "TICKET_DESK_BIND";
pub const DATABASE_PATH_VARIABLE: &str = "TICKET_DESK_DATABASE_PATH";
pub const LOG_FILTER_VARIABLE: &str = "RUST_LOG";
pub const AGENT_EMAIL_VARIABLE: &str = "TICKET_DESK_AGENT_EMAIL";
pub const AGENT_PASSWORD_VARIABLE: &str = "TICKET_DESK_AGENT_PASSWORD";

pub const DEFAULT_BIND_ADDRESS: SocketAddr =
    SocketAddr::V4(SocketAddrV4::new(Ipv4Addr::LOCALHOST, 8080));
pub const DEFAULT_DATABASE_PATH: &str = "./ticket-desk.db";
pub const DEFAULT_LOG_FILTER: &str = "info";

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Settings {
    pub bind_address: SocketAddr,
    pub database_path: PathBuf,
    pub log_filter: String,
    pub agent_email: String,
    pub agent_password: SecretText,
}

#[derive(Clone, PartialEq, Eq)]
pub struct SecretText(String);

impl SecretText {
    pub fn expose(&self) -> &str {
        &self.0
    }
}

impl fmt::Debug for SecretText {
    fn fmt(&self, formatter: &mut fmt::Formatter<'_>) -> fmt::Result {
        formatter.write_str("SecretText(<redacted>)")
    }
}

#[derive(Debug, thiserror::Error)]
pub enum ConfigError {
    #[error("{variable}: {reason}")]
    Invalid {
        variable: &'static str,
        reason: String,
    },
}

pub fn load_settings() -> Result<Settings, ConfigError> {
    let bind_address = parse_bind_address(read_variable(BIND_VARIABLE)?)?;
    let database_path = parse_database_path(read_variable(DATABASE_PATH_VARIABLE)?)?;
    let log_filter =
        read_variable(LOG_FILTER_VARIABLE)?.unwrap_or_else(|| DEFAULT_LOG_FILTER.to_owned());
    let agent_email = require(AGENT_EMAIL_VARIABLE, read_variable(AGENT_EMAIL_VARIABLE)?)?;
    let agent_password = SecretText(require(
        AGENT_PASSWORD_VARIABLE,
        read_variable(AGENT_PASSWORD_VARIABLE)?,
    )?);
    Ok(Settings {
        bind_address,
        database_path,
        log_filter,
        agent_email,
        agent_password,
    })
}

fn require(name: &'static str, raw: Option<String>) -> Result<String, ConfigError> {
    raw.ok_or(ConfigError::Invalid {
        variable: name,
        reason: "is required".to_owned(),
    })
}

fn read_variable(name: &'static str) -> Result<Option<String>, ConfigError> {
    match env::var(name) {
        Ok(value) => Ok(Some(value)),
        Err(VarError::NotPresent) => Ok(None),
        Err(VarError::NotUnicode(_)) => Err(ConfigError::Invalid {
            variable: name,
            reason: "is not valid Unicode".to_owned(),
        }),
    }
}

fn parse_bind_address(raw: Option<String>) -> Result<SocketAddr, ConfigError> {
    let Some(value) = raw else {
        return Ok(DEFAULT_BIND_ADDRESS);
    };
    value.parse().map_err(|_| ConfigError::Invalid {
        variable: BIND_VARIABLE,
        reason: format!("`{value}` is not a socket address"),
    })
}

fn parse_database_path(raw: Option<String>) -> Result<PathBuf, ConfigError> {
    match raw {
        None => Ok(PathBuf::from(DEFAULT_DATABASE_PATH)),
        Some(value) if value.is_empty() => Err(ConfigError::Invalid {
            variable: DATABASE_PATH_VARIABLE,
            reason: "must not be empty".to_owned(),
        }),
        Some(value) => Ok(PathBuf::from(value)),
    }
}
