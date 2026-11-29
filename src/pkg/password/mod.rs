use std::sync::Arc;
use std::time::Duration;

use argon2::{Argon2, PasswordHasher as _};
use tokio::sync::{OwnedSemaphorePermit, Semaphore};
use tokio::time::timeout;

const MAX_CONCURRENT_HASHES: usize = 4;
const MAX_WAIT_FOR_TURN: Duration = Duration::from_secs(8);

#[derive(Clone)]
pub struct PasswordHasher {
    permits: Arc<Semaphore>,
}

#[derive(Debug, thiserror::Error)]
pub enum PasswordHashError {
    #[error("too many password hashes are waiting for a turn")]
    Busy,
    #[error("password hashing failed: {0}")]
    Failed(String),
}

impl Default for PasswordHasher {
    fn default() -> Self {
        Self::new()
    }
}

impl PasswordHasher {
    pub fn new() -> Self {
        Self {
            permits: Arc::new(Semaphore::new(MAX_CONCURRENT_HASHES)),
        }
    }

    pub async fn hash(&self, plaintext: &str) -> Result<String, PasswordHashError> {
        let turn = self.wait_for_turn().await?;
        let plaintext = plaintext.to_owned();
        tokio::task::spawn_blocking(move || {
            let _turn = turn;
            hash_with_argon2id(&plaintext)
        })
        .await
        .map_err(|error| PasswordHashError::Failed(error.to_string()))?
    }

    async fn wait_for_turn(&self) -> Result<OwnedSemaphorePermit, PasswordHashError> {
        let permit = timeout(MAX_WAIT_FOR_TURN, Arc::clone(&self.permits).acquire_owned())
            .await
            .map_err(|_| PasswordHashError::Busy)?;
        permit.map_err(|error| PasswordHashError::Failed(error.to_string()))
    }
}

fn hash_with_argon2id(plaintext: &str) -> Result<String, PasswordHashError> {
    Argon2::default()
        .hash_password(plaintext.as_bytes())
        .map(|hash| hash.to_string())
        .map_err(|error| PasswordHashError::Failed(error.to_string()))
}
