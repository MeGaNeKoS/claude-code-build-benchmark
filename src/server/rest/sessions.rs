use axum::Json;
use axum::Router;
use axum::extract::State;
use axum::extract::rejection::JsonRejection;
use axum::http::StatusCode;
use axum::routing::post;
use serde::{Deserialize, Serialize};
use time::format_description::well_known::Rfc3339;
use tracing::error;

use crate::services::accounts::email::Email;
use crate::services::accounts::password::Password;
use crate::services::accounts::service::SignInError;
use crate::services::accounts::session::IssuedSession;

use super::RestState;
use super::json_body::rejected_body;
use super::problem::{
    AppError, ErrorCode, INTERNAL_ERROR, INVALID_CREDENTIALS, RATE_LIMITED, SERVICE_BUSY,
};

pub fn session_routes() -> Router<RestState> {
    Router::new().route("/sessions", post(sign_in))
}

#[derive(Deserialize)]
struct SignInBody {
    email: String,
    password: String,
}

#[derive(Serialize)]
struct SessionBody {
    token: String,
    expires_at: String,
}

impl TryFrom<&IssuedSession> for SessionBody {
    type Error = time::error::Format;

    fn try_from(session: &IssuedSession) -> Result<Self, Self::Error> {
        Ok(Self {
            token: session.token.expose().to_owned(),
            expires_at: session.expires_at.format(&Rfc3339)?,
        })
    }
}

async fn sign_in(
    State(state): State<RestState>,
    body: Result<Json<SignInBody>, JsonRejection>,
) -> Result<(StatusCode, Json<SessionBody>), AppError> {
    let Json(body) = body.map_err(rejected_body)?;
    let (email, password) = parse_credentials(body).map_err(ErrorCode::error)?;
    let issued = state
        .accounts
        .sign_in(email, password)
        .await
        .map_err(sign_in_problem)?;
    let body = SessionBody::try_from(&issued).map_err(response_format_failed)?;
    Ok((StatusCode::CREATED, Json(body)))
}

fn parse_credentials(body: SignInBody) -> Result<(Email, Password), ErrorCode> {
    match (
        Email::parse(&body.email).ok(),
        Password::parse(body.password).ok(),
    ) {
        (Some(email), Some(password)) => Ok((email, password)),
        _ => Err(INVALID_CREDENTIALS),
    }
}

fn sign_in_problem(failure: SignInError) -> AppError {
    match failure {
        SignInError::InvalidCredentials => INVALID_CREDENTIALS.error(),
        SignInError::Locked { retry_after } => RATE_LIMITED.error().with_retry_after(retry_after),
        SignInError::Busy => SERVICE_BUSY.error(),
        SignInError::Unavailable(cause) => {
            error!(%cause, "sign in failed");
            INTERNAL_ERROR.error()
        }
    }
}

fn response_format_failed(cause: time::error::Format) -> AppError {
    error!(%cause, "formatting the issued session failed");
    INTERNAL_ERROR.error()
}
