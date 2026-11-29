use std::fmt::Display;

use axum::extract::rejection::JsonRejection;
use axum::http::StatusCode;

use super::problem::{AppError, PAYLOAD_TOO_LARGE, ProblemFieldError, REQUEST_INVALID};

const JSON_SYNTAX_DETAIL: &str = "The request body is not valid JSON.";
const MISSING_JSON_CONTENT_TYPE_DETAIL: &str = "The request content type must be application/json.";
const JSON_DATA_DETAIL: &str = "The request body lacks a field or has a field of the wrong type.";
const UNREADABLE_BODY_DETAIL: &str = "The request body could not be read.";
pub const INVALID_FIELDS_DETAIL: &str = "The request has invalid fields.";

pub fn rejected_body(rejection: JsonRejection) -> AppError {
    if rejection.status() == StatusCode::PAYLOAD_TOO_LARGE {
        return PAYLOAD_TOO_LARGE.error();
    }
    let detail = match rejection {
        JsonRejection::JsonSyntaxError(_) => JSON_SYNTAX_DETAIL,
        JsonRejection::MissingJsonContentType(_) => MISSING_JSON_CONTENT_TYPE_DETAIL,
        JsonRejection::JsonDataError(_) => JSON_DATA_DETAIL,
        _ => UNREADABLE_BODY_DETAIL,
    };
    AppError::new(REQUEST_INVALID, detail)
}

pub fn invalid_fields(field_errors: Vec<ProblemFieldError>) -> AppError {
    AppError::new(REQUEST_INVALID, INVALID_FIELDS_DETAIL).with_field_errors(field_errors)
}

pub fn field_error(field: &str, rule: impl Display) -> ProblemFieldError {
    ProblemFieldError {
        field: field.to_owned(),
        message: rule.to_string(),
    }
}
