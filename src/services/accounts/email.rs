use std::fmt;

const MAX_EMAIL_CHARS: usize = 254;

#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Email(String);

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum EmailError {
    TooLong,
    NotExactlyOneAt,
    NoTextBeforeAt,
    NoTextAfterAt,
}

impl Email {
    pub fn parse(raw: &str) -> Result<Email, EmailError> {
        let normalized = raw.trim().to_lowercase();
        if normalized.chars().count() > MAX_EMAIL_CHARS {
            return Err(EmailError::TooLong);
        }
        let mut parts = normalized.split('@');
        let (Some(local_part), Some(domain_part), None) = (parts.next(), parts.next(), parts.next())
        else {
            return Err(EmailError::NotExactlyOneAt);
        };
        if local_part.is_empty() {
            return Err(EmailError::NoTextBeforeAt);
        }
        if domain_part.is_empty() {
            return Err(EmailError::NoTextAfterAt);
        }
        Ok(Email(normalized))
    }

    pub fn as_str(&self) -> &str {
        &self.0
    }
}

impl fmt::Display for EmailError {
    fn fmt(&self, formatter: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            Self::TooLong => write!(
                formatter,
                "email must be at most {MAX_EMAIL_CHARS} characters"
            ),
            Self::NotExactlyOneAt => write!(formatter, "email must contain exactly one @"),
            Self::NoTextBeforeAt => write!(formatter, "email must have text before the @"),
            Self::NoTextAfterAt => write!(formatter, "email must have text after the @"),
        }
    }
}
