use axum::Json;
use axum::Router;
use axum::extract::State;
use axum::extract::rejection::JsonRejection;
use axum::http::StatusCode;
use axum::routing::post;
use serde::{Deserialize, Serialize};
use time::format_description::well_known::Rfc3339;
use tracing::error;

use crate::services::accounts::account::Account;
use crate::services::accounts::email::Email;
use crate::services::accounts::password::Password;
use crate::services::accounts::service::SignUpError;

use super::RestState;
use super::json_body::rejected_body;
use super::problem::{
    AppError, EMAIL_TAKEN, INTERNAL_ERROR, ProblemFieldError, REQUEST_INVALID, SERVICE_BUSY,
};

const INVALID_FIELDS_DETAIL: &str = "The request has invalid fields.";

pub fn account_routes() -> Router<RestState> {
    Router::new().route("/accounts", post(sign_up))
}

#[derive(Deserialize)]
struct SignUpBody {
    email: String,
    password: String,
}

#[derive(Serialize)]
struct AccountBody {
    id: String,
    email: String,
    role: &'static str,
    created_at: String,
}

impl TryFrom<&Account> for AccountBody {
    type Error = time::error::Format;

    fn try_from(account: &Account) -> Result<Self, Self::Error> {
        Ok(Self {
            id: account.id.as_uuid().to_string(),
            email: account.email.as_str().to_owned(),
            role: account.role.as_str(),
            created_at: account.created_at.format(&Rfc3339)?,
        })
    }
}

async fn sign_up(
    State(state): State<RestState>,
    body: Result<Json<SignUpBody>, JsonRejection>,
) -> Result<(StatusCode, Json<AccountBody>), AppError> {
    let Json(body) = body.map_err(rejected_body)?;
    let (email, password) = parse_sign_up(body).map_err(invalid_fields)?;
    let account = state
        .accounts
        .sign_up(email, password)
        .await
        .map_err(sign_up_problem)?;
    let body = AccountBody::try_from(&account).map_err(response_format_failed)?;
    Ok((StatusCode::CREATED, Json(body)))
}

fn invalid_fields(field_errors: Vec<ProblemFieldError>) -> AppError {
    AppError::new(REQUEST_INVALID, INVALID_FIELDS_DETAIL).with_field_errors(field_errors)
}

fn parse_sign_up(body: SignUpBody) -> Result<(Email, Password), Vec<ProblemFieldError>> {
    let email = Email::parse(&body.email).map_err(|error| field_error("email", error));
    let password = Password::parse(body.password).map_err(|error| field_error("password", error));
    match (email, password) {
        (Ok(email), Ok(password)) => Ok((email, password)),
        (email, password) => {
            let field_errors = [email.err(), password.err()]
                .into_iter()
                .flatten()
                .collect();
            Err(field_errors)
        }
    }
}

fn field_error(field: &str, rule: impl std::fmt::Display) -> ProblemFieldError {
    ProblemFieldError {
        field: field.to_owned(),
        message: rule.to_string(),
    }
}

fn sign_up_problem(failure: SignUpError) -> AppError {
    match failure {
        SignUpError::EmailTaken => EMAIL_TAKEN.error(),
        SignUpError::Busy => SERVICE_BUSY.error(),
        SignUpError::Unavailable(cause) => {
            error!(%cause, "sign up failed");
            INTERNAL_ERROR.error()
        }
    }
}

fn response_format_failed(cause: time::error::Format) -> AppError {
    error!(%cause, "formatting the created account failed");
    INTERNAL_ERROR.error()
}
