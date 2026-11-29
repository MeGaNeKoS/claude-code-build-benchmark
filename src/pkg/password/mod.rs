use std::sync::Arc;
use std::time::Duration;

use argon2::password_hash;
use argon2::{Argon2, PasswordHash, PasswordHasher as _, PasswordVerifier};
use tokio::sync::{OwnedSemaphorePermit, Semaphore};
use tokio::time::timeout;

const MAX_CONCURRENT_HASHES: usize = 4;
const MAX_WAIT_FOR_TURN: Duration = Duration::from_secs(8);
const DECOY_PLAINTEXT: &str = "decoy password for accounts that do not exist";

#[derive(Clone)]
pub struct PasswordHasher {
    permits: Arc<Semaphore>,
    decoy_hash: String,
}

#[derive(Debug, thiserror::Error)]
pub enum PasswordHashError {
    #[error("too many password checks are waiting for a turn")]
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
            decoy_hash: build_decoy_hash(),
        }
    }

    pub async fn hash(&self, plaintext: &str) -> Result<String, PasswordHashError> {
        let plaintext = plaintext.to_owned();
        self.run_on_turn(move || hash_with_argon2id(&plaintext))
            .await
    }

    pub async fn verify(&self, plaintext: &str, phc_hash: &str) -> Result<bool, PasswordHashError> {
        let plaintext = plaintext.to_owned();
        let phc_hash = phc_hash.to_owned();
        self.run_on_turn(move || verify_with_argon2id(&plaintext, &phc_hash))
            .await
    }

    pub async fn verify_against_decoy(&self, plaintext: &str) -> Result<(), PasswordHashError> {
        self.verify(plaintext, &self.decoy_hash)
            .await
            .map(|_matched| ())
    }

    async fn run_on_turn<Output, Work>(&self, work: Work) -> Result<Output, PasswordHashError>
    where
        Output: Send + 'static,
        Work: FnOnce() -> Result<Output, PasswordHashError> + Send + 'static,
    {
        let turn = self.wait_for_turn().await?;
        tokio::task::spawn_blocking(move || {
            let _turn = turn;
            work()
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

fn build_decoy_hash() -> String {
    hash_with_argon2id(DECOY_PLAINTEXT)
        .unwrap_or_else(|error| panic!("cannot build the decoy password hash: {error}"))
}

fn hash_with_argon2id(plaintext: &str) -> Result<String, PasswordHashError> {
    Argon2::default()
        .hash_password(plaintext.as_bytes())
        .map(|hash| hash.to_string())
        .map_err(|error| PasswordHashError::Failed(error.to_string()))
}

fn verify_with_argon2id(plaintext: &str, phc_hash: &str) -> Result<bool, PasswordHashError> {
    let parsed = PasswordHash::new(phc_hash)
        .map_err(|error| PasswordHashError::Failed(error.to_string()))?;
    match Argon2::default().verify_password(plaintext.as_bytes(), &parsed) {
        Ok(()) => Ok(true),
        Err(password_hash::Error::PasswordInvalid) => Ok(false),
        Err(error) => Err(PasswordHashError::Failed(error.to_string())),
    }
}
