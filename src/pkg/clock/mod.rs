use std::{
    error::Error,
    fmt::{Display, Formatter},
    time::{SystemTime, UNIX_EPOCH},
};

#[derive(Clone, Copy, Eq, Ord, PartialEq, PartialOrd)]
pub struct UtcMillis(i64);

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub enum ClockError {
    BeforeUnixEpoch,
    TimestampOutOfRange,
}

impl Display for ClockError {
    fn fmt(&self, formatter: &mut Formatter<'_>) -> std::fmt::Result {
        match self {
            Self::BeforeUnixEpoch => formatter.write_str("system time is before the Unix epoch"),
            Self::TimestampOutOfRange => formatter.write_str("timestamp is out of range"),
        }
    }
}

impl Error for ClockError {}

impl UtcMillis {
    pub fn from_database(value: i64) -> Result<Self, ClockError> {
        if value < 0 {
            return Err(ClockError::TimestampOutOfRange);
        }
        Ok(Self(value))
    }

    pub fn as_i64(self) -> i64 {
        self.0
    }

    pub fn checked_add(self, milliseconds: i64) -> Result<Self, ClockError> {
        self.0
            .checked_add(milliseconds)
            .map(Self)
            .ok_or(ClockError::TimestampOutOfRange)
    }
}

pub trait Clock: Send + Sync {
    fn now(&self) -> Result<UtcMillis, ClockError>;
}

#[derive(Clone, Copy, Default)]
pub struct SystemClock;

impl Clock for SystemClock {
    fn now(&self) -> Result<UtcMillis, ClockError> {
        let elapsed = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .map_err(|_| ClockError::BeforeUnixEpoch)?;
        let milliseconds =
            i64::try_from(elapsed.as_millis()).map_err(|_| ClockError::TimestampOutOfRange)?;
        UtcMillis::from_database(milliseconds)
    }
}
