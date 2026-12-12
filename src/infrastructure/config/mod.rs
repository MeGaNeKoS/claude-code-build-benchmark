use std::{
    env,
    error::Error,
    fmt::{Display, Formatter},
    fs,
    net::SocketAddr,
    path::{Path, PathBuf},
};

pub struct Settings {
    pub database_path: PathBuf,
    pub bind_address: SocketAddr,
    pub agent_credentials: AgentCredentials,
}

pub struct AgentCredentials {
    pub email: String,
    pub password: String,
}

#[derive(Debug)]
pub enum ConfigError {
    MissingEnvironment(&'static str),
    NonUnicodeEnvironment(&'static str),
    EmptyEnvironment(&'static str),
    InvalidDatabasePath,
    InvalidBindAddress,
    AgentPasswordFileUnreadable(std::io::Error),
    AgentPasswordFileNotUtf8(std::string::FromUtf8Error),
}

impl Display for ConfigError {
    fn fmt(&self, formatter: &mut Formatter<'_>) -> std::fmt::Result {
        match self {
            Self::MissingEnvironment(name) => write!(formatter, "{name} is required"),
            Self::NonUnicodeEnvironment(name) => write!(formatter, "{name} must be Unicode"),
            Self::EmptyEnvironment(name) => write!(formatter, "{name} must not be empty"),
            Self::InvalidDatabasePath => formatter.write_str("database path is invalid"),
            Self::InvalidBindAddress => formatter.write_str("bind address is invalid"),
            Self::AgentPasswordFileUnreadable(_) => {
                formatter.write_str("agent password file could not be read")
            }
            Self::AgentPasswordFileNotUtf8(_) => {
                formatter.write_str("agent password file must contain UTF-8")
            }
        }
    }
}

impl Error for ConfigError {
    fn source(&self) -> Option<&(dyn Error + 'static)> {
        match self {
            Self::AgentPasswordFileUnreadable(error) => Some(error),
            Self::AgentPasswordFileNotUtf8(error) => Some(error),
            Self::MissingEnvironment(_)
            | Self::NonUnicodeEnvironment(_)
            | Self::EmptyEnvironment(_)
            | Self::InvalidDatabasePath
            | Self::InvalidBindAddress => None,
        }
    }
}

pub fn load() -> Result<Settings, ConfigError> {
    Ok(Settings {
        database_path: configured_database_path()?,
        bind_address: configured_bind_address()?,
        agent_credentials: configured_agent_credentials()?,
    })
}

fn configured_value(name: &'static str) -> Result<String, ConfigError> {
    let value = env::var(name).map_err(|error| match error {
        env::VarError::NotPresent => ConfigError::MissingEnvironment(name),
        env::VarError::NotUnicode(_) => ConfigError::NonUnicodeEnvironment(name),
    })?;
    if value.is_empty() {
        return Err(ConfigError::EmptyEnvironment(name));
    }
    Ok(value)
}

fn configured_database_path() -> Result<PathBuf, ConfigError> {
    let raw_path = configured_value("TICKET_DESK_DB_PATH")?;
    let database_path = PathBuf::from(raw_path);
    if database_path.as_os_str() == ":memory:" || database_path.file_name().is_none() {
        return Err(ConfigError::InvalidDatabasePath);
    }
    Ok(database_path)
}

fn configured_bind_address() -> Result<SocketAddr, ConfigError> {
    match env::var("TICKET_DESK_BIND") {
        Ok(raw_address) if raw_address.is_empty() => {
            Err(ConfigError::EmptyEnvironment("TICKET_DESK_BIND"))
        }
        Ok(raw_address) => raw_address
            .parse()
            .map_err(|_| ConfigError::InvalidBindAddress),
        Err(env::VarError::NotPresent) => Ok(SocketAddr::from(([127, 0, 0, 1], 8080))),
        Err(env::VarError::NotUnicode(_)) => {
            Err(ConfigError::NonUnicodeEnvironment("TICKET_DESK_BIND"))
        }
    }
}

fn configured_agent_credentials() -> Result<AgentCredentials, ConfigError> {
    let email = configured_value("TICKET_DESK_AGENT_EMAIL")?;
    let password_path = PathBuf::from(configured_value("TICKET_DESK_AGENT_PASSWORD_FILE")?);
    let password = read_agent_password(&password_path)?;
    if password.is_empty() {
        return Err(ConfigError::EmptyEnvironment(
            "TICKET_DESK_AGENT_PASSWORD_FILE",
        ));
    }
    Ok(AgentCredentials { email, password })
}

fn read_agent_password(path: &Path) -> Result<String, ConfigError> {
    let bytes = fs::read(path).map_err(ConfigError::AgentPasswordFileUnreadable)?;
    String::from_utf8(bytes).map_err(ConfigError::AgentPasswordFileNotUtf8)
}
