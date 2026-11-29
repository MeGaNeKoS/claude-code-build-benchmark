use axum::extract::Request;
use std::time::Duration;

use axum::http::{HeaderMap, HeaderValue, StatusCode, header};
use axum::middleware::Next;
use axum::response::{IntoResponse, Response};
use serde::Serialize;
use tracing::error;

use super::request_id::request_id_of;

const PROBLEM_CONTENT_TYPE: &str = "application/problem+json";
const PROBLEM_INSTANCE_PREFIX: &str = "/problems/";
const BEARER_CHALLENGE: &str = "Bearer";

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct ErrorCode {
    pub name: &'static str,
    pub title: &'static str,
    pub status: StatusCode,
    pub problem_type: &'static str,
    pub detail: &'static str,
}

impl ErrorCode {
    pub fn error(self) -> AppError {
        AppError::new(self, self.detail)
    }
}

pub const REQUEST_INVALID: ErrorCode = ErrorCode {
    name: "request_invalid",
    title: "Request is invalid",
    status: StatusCode::BAD_REQUEST,
    problem_type: "urn:ticket-desk:problem:request-invalid",
    detail: "The request could not be parsed.",
};

pub const NOT_FOUND: ErrorCode = ErrorCode {
    name: "not_found",
    title: "Not found",
    status: StatusCode::NOT_FOUND,
    problem_type: "urn:ticket-desk:problem:not-found",
    detail: "No resource exists at this path.",
};

pub const METHOD_NOT_ALLOWED: ErrorCode = ErrorCode {
    name: "method_not_allowed",
    title: "Method not allowed",
    status: StatusCode::METHOD_NOT_ALLOWED,
    problem_type: "urn:ticket-desk:problem:method-not-allowed",
    detail: "This path does not accept this method.",
};

pub const PAYLOAD_TOO_LARGE: ErrorCode = ErrorCode {
    name: "payload_too_large",
    title: "Payload too large",
    status: StatusCode::PAYLOAD_TOO_LARGE,
    problem_type: "urn:ticket-desk:problem:payload-too-large",
    detail: "The request body is larger than the 64 KiB limit.",
};

pub const UNSUPPORTED_MEDIA_TYPE: ErrorCode = ErrorCode {
    name: "unsupported_media_type",
    title: "Unsupported media type",
    status: StatusCode::UNSUPPORTED_MEDIA_TYPE,
    problem_type: "urn:ticket-desk:problem:unsupported-media-type",
    detail: "The request content type is not supported.",
};

pub const REQUEST_UNPROCESSABLE: ErrorCode = ErrorCode {
    name: "request_unprocessable",
    title: "Request is unprocessable",
    status: StatusCode::UNPROCESSABLE_ENTITY,
    problem_type: "urn:ticket-desk:problem:request-unprocessable",
    detail: "The request body does not match the expected shape.",
};

pub const INTERNAL_ERROR: ErrorCode = ErrorCode {
    name: "internal_error",
    title: "Internal error",
    status: StatusCode::INTERNAL_SERVER_ERROR,
    problem_type: "urn:ticket-desk:problem:internal-error",
    detail: "The server failed to process the request.",
};

pub const SERVICE_UNAVAILABLE: ErrorCode = ErrorCode {
    name: "service_unavailable",
    title: "Service unavailable",
    status: StatusCode::SERVICE_UNAVAILABLE,
    problem_type: "urn:ticket-desk:problem:service-unavailable",
    detail: "The service cannot answer this request now.",
};

pub const EMAIL_TAKEN: ErrorCode = ErrorCode {
    name: "email_taken",
    title: "Email already taken",
    status: StatusCode::CONFLICT,
    problem_type: "urn:ticket-desk:problem:email-taken",
    detail: "The email already has an account.",
};

pub const SERVICE_BUSY: ErrorCode = ErrorCode {
    name: "service_busy",
    title: "Service busy",
    status: StatusCode::SERVICE_UNAVAILABLE,
    problem_type: "urn:ticket-desk:problem:service-busy",
    detail: "The service is busy with other requests; try again shortly.",
};

pub const INVALID_CREDENTIALS: ErrorCode = ErrorCode {
    name: "invalid_credentials",
    title: "Invalid credentials",
    status: StatusCode::UNAUTHORIZED,
    problem_type: "urn:ticket-desk:problem:invalid-credentials",
    detail: "The email or password is incorrect.",
};

pub const AUTHORIZATION_REQUIRED: ErrorCode = ErrorCode {
    name: "authorization_required",
    title: "Authorization required",
    status: StatusCode::UNAUTHORIZED,
    problem_type: "urn:ticket-desk:problem:authorization-required",
    detail: "Send the session token in an Authorization header as a Bearer token.",
};

pub const AUTHORIZATION_INVALID: ErrorCode = ErrorCode {
    name: "authorization_invalid",
    title: "Authorization invalid",
    status: StatusCode::UNAUTHORIZED,
    problem_type: "urn:ticket-desk:problem:authorization-invalid",
    detail: "The session token is malformed, unknown, or expired.",
};

pub const PERMISSION_REQUIRED: ErrorCode = ErrorCode {
    name: "permission_required",
    title: "Permission required",
    status: StatusCode::FORBIDDEN,
    problem_type: "urn:ticket-desk:problem:permission-required",
    detail: "Agents do not open tickets.",
};

pub const TICKET_CLOSED: ErrorCode = ErrorCode {
    name: "ticket_closed",
    title: "Ticket is closed",
    status: StatusCode::CONFLICT,
    problem_type: "urn:ticket-desk:problem:ticket-closed",
    detail: "This ticket is closed; nothing on it changes.",
};

pub const TICKET_TRANSITION_REFUSED: ErrorCode = ErrorCode {
    name: "ticket_transition_refused",
    title: "Ticket change refused",
    status: StatusCode::CONFLICT,
    problem_type: "urn:ticket-desk:problem:ticket-transition-refused",
    detail: "This change does not apply to the ticket's current status.",
};

pub const REOPEN_WINDOW_ENDED: ErrorCode = ErrorCode {
    name: "reopen_window_ended",
    title: "Reopen window ended",
    status: StatusCode::CONFLICT,
    problem_type: "urn:ticket-desk:problem:reopen-window-ended",
    detail: "The 7 day window to reopen this ticket has ended.",
};

pub const RATE_LIMITED: ErrorCode = ErrorCode {
    name: "rate_limited",
    title: "Too many failed sign ins",
    status: StatusCode::TOO_MANY_REQUESTS,
    problem_type: "urn:ticket-desk:problem:rate-limited",
    detail: "Too many failed sign in attempts for this email; try again later.",
};

pub const ERROR_CODES: [ErrorCode; 8] = [
    REQUEST_INVALID,
    NOT_FOUND,
    METHOD_NOT_ALLOWED,
    PAYLOAD_TOO_LARGE,
    UNSUPPORTED_MEDIA_TYPE,
    REQUEST_UNPROCESSABLE,
    INTERNAL_ERROR,
    SERVICE_UNAVAILABLE,
];

#[derive(Clone, Debug, Serialize)]
pub struct ProblemFieldError {
    pub field: String,
    pub message: String,
}

#[derive(Clone, Debug)]
pub struct AppError {
    code: ErrorCode,
    message: String,
    field_errors: Vec<ProblemFieldError>,
    retry_after: Option<Duration>,
}

impl AppError {
    pub fn new(code: ErrorCode, message: impl Into<String>) -> Self {
        Self {
            code,
            message: message.into(),
            field_errors: Vec::new(),
            retry_after: None,
        }
    }

    pub fn with_field_errors(self, field_errors: Vec<ProblemFieldError>) -> Self {
        Self {
            field_errors,
            ..self
        }
    }

    pub fn with_retry_after(self, retry_after: Duration) -> Self {
        Self {
            retry_after: Some(retry_after),
            ..self
        }
    }
}

impl IntoResponse for AppError {
    fn into_response(self) -> Response {
        let mut response = self.code.status.into_response();
        response.extensions_mut().insert(self);
        response
    }
}

pub async fn render_error_responses(request: Request, next: Next) -> Response {
    let request_id = request_id_of(request.headers()).to_owned();
    let response = next.run(request).await;
    if !(response.status().is_client_error() || response.status().is_server_error()) {
        return response;
    }
    let error = error_for_response(&response);
    problem_response(&error, &request_id, response.headers())
}

fn error_for_response(response: &Response) -> AppError {
    if let Some(error) = response.extensions().get::<AppError>() {
        return error.clone();
    }
    match ERROR_CODES
        .iter()
        .find(|code| code.status == response.status())
    {
        Some(code) => code.error(),
        None => {
            error!(
                status = response.status().as_u16(),
                "error status has no problem category"
            );
            INTERNAL_ERROR.error()
        }
    }
}

#[derive(Serialize)]
struct ProblemDetails<'a> {
    #[serde(rename = "type")]
    problem_type: &'a str,
    title: &'a str,
    status: u16,
    detail: &'a str,
    instance: &'a str,
    code: &'a str,
    request_id: &'a str,
    errors: &'a [ProblemFieldError],
}

fn problem_response(error: &AppError, request_id: &str, original_headers: &HeaderMap) -> Response {
    let instance = format!("{PROBLEM_INSTANCE_PREFIX}{request_id}");
    let body = ProblemDetails {
        problem_type: error.code.problem_type,
        title: error.code.title,
        status: error.code.status.as_u16(),
        detail: &error.message,
        instance: &instance,
        code: error.code.name,
        request_id,
        errors: &error.field_errors,
    };
    let bytes = serde_json::to_vec(&body).expect("problem details hold only strings and integers");
    let mut response = (error.code.status, bytes).into_response();
    let headers = response.headers_mut();
    headers.insert(
        header::CONTENT_TYPE,
        axum::http::HeaderValue::from_static(PROBLEM_CONTENT_TYPE),
    );
    if error.code.status == StatusCode::UNAUTHORIZED {
        headers.insert(
            header::WWW_AUTHENTICATE,
            HeaderValue::from_static(BEARER_CHALLENGE),
        );
    }
    if let Some(retry_after) = error.retry_after {
        headers.insert(
            header::RETRY_AFTER,
            HeaderValue::from(retry_after.as_secs()),
        );
    }
    for (name, value) in original_headers {
        if name != header::CONTENT_TYPE && name != header::CONTENT_LENGTH {
            headers.append(name, value.clone());
        }
    }
    response
}
