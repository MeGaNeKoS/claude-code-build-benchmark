use std::fmt;

const MAX_DESCRIPTION_CHARS: usize = 10_000;

#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Description(String);

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum DescriptionError {
    Empty,
    TooLong,
}

impl Description {
    pub fn parse(raw: &str) -> Result<Description, DescriptionError> {
        let trimmed = raw.trim();
        if trimmed.is_empty() {
            return Err(DescriptionError::Empty);
        }
        if trimmed.chars().count() > MAX_DESCRIPTION_CHARS {
            return Err(DescriptionError::TooLong);
        }
        Ok(Description(trimmed.to_owned()))
    }

    pub fn as_str(&self) -> &str {
        &self.0
    }
}

impl std::error::Error for DescriptionError {}

impl fmt::Display for DescriptionError {
    fn fmt(&self, formatter: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            Self::Empty => write!(formatter, "description must not be empty"),
            Self::TooLong => write!(
                formatter,
                "description must be at most {MAX_DESCRIPTION_CHARS} characters"
            ),
        }
    }
}
