use axum::extract::FromRequestParts;
use axum::http::HeaderValue;
use axum::http::header::AUTHORIZATION;
use axum::http::request::Parts;
use tracing::error;

use crate::services::accounts::actor::Actor;
use crate::services::accounts::service::AuthenticateError;
use crate::services::accounts::session::SessionToken;

use super::RestState;
use super::problem::{AUTHORIZATION_INVALID, AUTHORIZATION_REQUIRED, AppError, INTERNAL_ERROR};

const BEARER_SCHEME: &str = "Bearer";

pub struct CurrentActor(pub Actor);

impl FromRequestParts<RestState> for CurrentActor {
    type Rejection = AppError;

    async fn from_request_parts(
        parts: &mut Parts,
        state: &RestState,
    ) -> Result<Self, Self::Rejection> {
        let header = parts
            .headers
            .get(AUTHORIZATION)
            .ok_or_else(|| AUTHORIZATION_REQUIRED.error())?;
        let token = bearer_token(header).ok_or_else(|| AUTHORIZATION_INVALID.error())?;
        state
            .accounts
            .authenticate(&token)
            .await
            .map(CurrentActor)
            .map_err(authentication_problem)
    }
}

fn bearer_token(header: &HeaderValue) -> Option<SessionToken> {
    let text = header.to_str().ok()?;
    let (scheme, token) = text.split_once(' ')?;
    if !scheme.eq_ignore_ascii_case(BEARER_SCHEME) {
        return None;
    }
    SessionToken::parse(token)
}

fn authentication_problem(failure: AuthenticateError) -> AppError {
    match failure {
        AuthenticateError::Invalid => AUTHORIZATION_INVALID.error(),
        AuthenticateError::Unavailable(cause) => {
            error!(%cause, "authenticating the session failed");
            INTERNAL_ERROR.error()
        }
    }
}
