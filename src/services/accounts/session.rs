use std::fmt;

use base64::Engine;
use base64::engine::general_purpose::URL_SAFE_NO_PAD;
use rand::TryCryptoRng;
use sha2::{Digest, Sha256};
use time::{Duration, OffsetDateTime};

use super::account::AccountId;

const TOKEN_BYTES: usize = 32;
const TOKEN_CHARS: usize = 43;
const SESSION_LIFETIME: Duration = Duration::hours(24);

pub struct SessionToken(String);

#[derive(Debug, thiserror::Error)]
pub enum SessionTokenError {
    #[error("the random source failed: {0}")]
    Random(String),
}

impl SessionToken {
    pub fn generate<R: TryCryptoRng>(random: &mut R) -> Result<SessionToken, SessionTokenError> {
        let mut bytes = [0u8; TOKEN_BYTES];
        random
            .try_fill_bytes(&mut bytes)
            .map_err(|error| SessionTokenError::Random(error.to_string()))?;
        Ok(SessionToken(URL_SAFE_NO_PAD.encode(bytes)))
    }

    pub fn parse(raw: &str) -> Option<SessionToken> {
        let well_formed = raw.len() == TOKEN_CHARS && raw.bytes().all(is_base64url_byte);
        well_formed.then(|| SessionToken(raw.to_owned()))
    }

    pub fn digest(&self) -> String {
        URL_SAFE_NO_PAD.encode(Sha256::digest(self.0.as_bytes()))
    }

    pub fn expose(&self) -> &str {
        &self.0
    }
}

impl fmt::Debug for SessionToken {
    fn fmt(&self, formatter: &mut fmt::Formatter<'_>) -> fmt::Result {
        formatter.write_str("SessionToken(<redacted>)")
    }
}

fn is_base64url_byte(byte: u8) -> bool {
    byte.is_ascii_alphanumeric() || byte == b'-' || byte == b'_'
}

pub fn session_is_live(expires_at: OffsetDateTime, now: OffsetDateTime) -> bool {
    now < expires_at
}

pub struct NewSession {
    pub token_digest: String,
    pub account_id: AccountId,
    pub created_at: OffsetDateTime,
    pub expires_at: OffsetDateTime,
}

impl NewSession {
    pub fn starting(token: &SessionToken, account_id: AccountId, now: OffsetDateTime) -> Self {
        Self {
            token_digest: token.digest(),
            account_id,
            created_at: now,
            expires_at: now + SESSION_LIFETIME,
        }
    }
}

pub struct IssuedSession {
    pub token: SessionToken,
    pub expires_at: OffsetDateTime,
}
