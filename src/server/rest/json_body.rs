use axum::extract::rejection::JsonRejection;
use axum::http::StatusCode;

use super::problem::{AppError, PAYLOAD_TOO_LARGE, REQUEST_INVALID};

const JSON_SYNTAX_DETAIL: &str = "The request body is not valid JSON.";
const MISSING_JSON_CONTENT_TYPE_DETAIL: &str = "The request content type must be application/json.";
const JSON_DATA_DETAIL: &str = "The request body lacks a field or has a field of the wrong type.";
const UNREADABLE_BODY_DETAIL: &str = "The request body could not be read.";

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
