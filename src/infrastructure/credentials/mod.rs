use std::sync::{Arc, OnceLock};

use argon2::password_hash::{
    Error as PasswordHashError, PasswordHash as EncodedPasswordHash, PasswordHasher,
    PasswordVerifier, SaltString,
};
use argon2::{Algorithm, Argon2, Params, Version};
use base64::{Engine, engine::general_purpose::URL_SAFE_NO_PAD};
use sha2::{Digest, Sha256};
use tokio::sync::Semaphore;

use crate::services::accounts::{
    AccountFuture, BearerToken, CredentialError, CredentialPort, Password, PasswordHash,
    SessionTokenDigest,
};

const PASSWORD_WORK_LIMIT: usize = 4;
const PASSWORD_MEMORY_KIB: u32 = 19 * 1024;
const PASSWORD_ITERATIONS: u32 = 2;
const PASSWORD_LANES: u32 = 1;
const TOKEN_BYTES: usize = 32;
const TOKEN_TEXT_BYTES: usize = 43;

pub struct ArgonCredentials {
    password_work: Arc<Semaphore>,
    dummy_hash: OnceLock<PasswordHash>,
}

impl ArgonCredentials {
    pub async fn new() -> Result<Arc<Self>, CredentialError> {
        let credentials = Arc::new(Self {
            password_work: Arc::new(Semaphore::new(PASSWORD_WORK_LIMIT)),
            dummy_hash: OnceLock::new(),
        });
        let dummy_hash = credentials
            .hash_password(Password::for_dummy_password_check())
            .await?;
        credentials
            .dummy_hash
            .set(dummy_hash)
            .map_err(|_| CredentialError::DummyHashUnavailable)?;
        Ok(credentials)
    }
}

impl CredentialPort for ArgonCredentials {
    fn hash_password(
        &self,
        password: Password,
    ) -> AccountFuture<'_, Result<PasswordHash, CredentialError>> {
        let password_work = self.password_work.clone();
        Box::pin(async move {
            let permit = password_work
                .try_acquire_owned()
                .map_err(|_| CredentialError::Busy)?;
            tokio::task::spawn_blocking(move || {
                let _permit = permit;
                hash_password_blocking(password)
            })
            .await
            .map_err(|_| CredentialError::WorkerFailed)?
        })
    }

    fn verify_password(
        &self,
        password: Password,
        password_hash: PasswordHash,
    ) -> AccountFuture<'_, Result<bool, CredentialError>> {
        let password_work = self.password_work.clone();
        Box::pin(async move {
            let permit = password_work
                .try_acquire_owned()
                .map_err(|_| CredentialError::Busy)?;
            tokio::task::spawn_blocking(move || {
                let _permit = permit;
                verify_password_blocking(password, password_hash)
            })
            .await
            .map_err(|_| CredentialError::WorkerFailed)?
        })
    }

    fn dummy_password_hash(&self) -> Result<PasswordHash, CredentialError> {
        self.dummy_hash
            .get()
            .cloned()
            .ok_or(CredentialError::DummyHashUnavailable)
    }

    fn new_session_token(&self) -> Result<(BearerToken, SessionTokenDigest), CredentialError> {
        let mut token_bytes = [0; TOKEN_BYTES];
        getrandom::fill(&mut token_bytes).map_err(|_| CredentialError::RandomSourceFailed)?;
        let encoded_token = URL_SAFE_NO_PAD.encode(token_bytes);
        let digest = Sha256::digest(token_bytes).into();
        Ok((
            BearerToken::from_encoded(encoded_token),
            SessionTokenDigest::from_bytes(digest),
        ))
    }

    fn digest_presented_token(&self, token: &str) -> Result<SessionTokenDigest, CredentialError> {
        if token.len() != TOKEN_TEXT_BYTES {
            return Err(CredentialError::MalformedToken);
        }
        let token_bytes = URL_SAFE_NO_PAD
            .decode(token)
            .map_err(|_| CredentialError::MalformedToken)?;
        let token_bytes: [u8; TOKEN_BYTES] = token_bytes
            .try_into()
            .map_err(|_| CredentialError::MalformedToken)?;
        if URL_SAFE_NO_PAD.encode(token_bytes) != token {
            return Err(CredentialError::MalformedToken);
        }
        let digest = Sha256::digest(token_bytes).into();
        Ok(SessionTokenDigest::from_bytes(digest))
    }
}

fn hash_password_blocking(password: Password) -> Result<PasswordHash, CredentialError> {
    let mut salt_bytes = [0; 16];
    getrandom::fill(&mut salt_bytes).map_err(|_| CredentialError::RandomSourceFailed)?;
    let salt =
        SaltString::encode_b64(&salt_bytes).map_err(|_| CredentialError::PasswordHashFailed)?;
    let password_hash = configured_argon2()?
        .hash_password(password.as_bytes(), &salt)
        .map_err(|_| CredentialError::PasswordHashFailed)?;
    PasswordHash::from_encoded(password_hash.to_string())
        .map_err(|_| CredentialError::PasswordHashFailed)
}

fn verify_password_blocking(
    password: Password,
    password_hash: PasswordHash,
) -> Result<bool, CredentialError> {
    let parsed_hash = EncodedPasswordHash::new(password_hash.as_str())
        .map_err(|_| CredentialError::InvalidStoredPasswordHash)?;
    match configured_argon2()?.verify_password(password.as_bytes(), &parsed_hash) {
        Ok(()) => Ok(true),
        Err(PasswordHashError::Password) => Ok(false),
        Err(_) => Err(CredentialError::InvalidStoredPasswordHash),
    }
}

fn configured_argon2() -> Result<Argon2<'static>, CredentialError> {
    let parameters = Params::new(
        PASSWORD_MEMORY_KIB,
        PASSWORD_ITERATIONS,
        PASSWORD_LANES,
        None,
    )
    .map_err(|_| CredentialError::PasswordHashFailed)?;
    Ok(Argon2::new(Algorithm::Argon2id, Version::V0x13, parameters))
}
