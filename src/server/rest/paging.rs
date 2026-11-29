use axum::extract::rejection::QueryRejection;
use base64::Engine;
use base64::engine::general_purpose::URL_SAFE_NO_PAD;
use serde::Deserialize;
use uuid::{Bytes, Uuid};

use crate::services::tickets::page::{PageSize, PageSizeError};

use super::json_body::{field_error, invalid_fields};
use super::problem::{AppError, ProblemFieldError};

pub const INVALID_CURSOR_RULE: &str = "cursor must be a cursor from a previous page";
const QUERY_UNREADABLE_RULE: &str = "the query string could not be read";

#[derive(Deserialize)]
pub struct ListQuery {
    limit: Option<String>,
    cursor: Option<String>,
}

pub fn parse_list_query(
    query: ListQuery,
) -> Result<(PageSize, Option<Uuid>), Vec<ProblemFieldError>> {
    let page_size = parse_limit(query.limit.as_deref());
    let after = parse_cursor(query.cursor.as_deref());
    match (page_size, after) {
        (Ok(page_size), Ok(after)) => Ok((page_size, after)),
        (page_size, after) => {
            let field_errors = [page_size.err(), after.err()]
                .into_iter()
                .flatten()
                .collect();
            Err(field_errors)
        }
    }
}

fn parse_limit(raw: Option<&str>) -> Result<PageSize, ProblemFieldError> {
    let count = raw
        .map(str::parse::<u32>)
        .transpose()
        .map_err(|_| field_error("limit", PageSizeError))?;
    PageSize::parse(count).map_err(|rule| field_error("limit", rule))
}

fn parse_cursor(raw: Option<&str>) -> Result<Option<Uuid>, ProblemFieldError> {
    raw.map(|raw| decode_cursor(raw).ok_or_else(|| field_error("cursor", INVALID_CURSOR_RULE)))
        .transpose()
}

pub fn encode_cursor(id: Uuid) -> String {
    URL_SAFE_NO_PAD.encode(id.as_bytes())
}

pub fn decode_cursor(raw: &str) -> Option<Uuid> {
    let bytes = URL_SAFE_NO_PAD.decode(raw).ok()?;
    let id_bytes: Bytes = bytes.try_into().ok()?;
    Some(Uuid::from_bytes(id_bytes))
}

pub fn query_unreadable(_rejection: QueryRejection) -> AppError {
    invalid_fields(vec![field_error("limit", QUERY_UNREADABLE_RULE)])
}
