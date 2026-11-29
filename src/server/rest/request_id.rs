use axum::extract::Request;
use axum::http::HeaderMap;
use axum::middleware::Next;
use axum::response::Response;

pub const REQUEST_ID_HEADER: &str = "x-request-id";

const MAX_REQUEST_ID_BYTES: usize = 128;
const FIRST_VISIBLE_ASCII: u8 = 0x21;
const LAST_VISIBLE_ASCII: u8 = 0x7E;

pub fn request_id_of(headers: &HeaderMap) -> &str {
    headers
        .get(REQUEST_ID_HEADER)
        .and_then(|value| value.to_str().ok())
        .unwrap_or_default()
}

pub fn is_acceptable_request_id(value: &[u8]) -> bool {
    (1..=MAX_REQUEST_ID_BYTES).contains(&value.len())
        && value
            .iter()
            .all(|byte| (FIRST_VISIBLE_ASCII..=LAST_VISIBLE_ASCII).contains(byte))
}

pub async fn drop_unacceptable_request_id(mut request: Request, next: Next) -> Response {
    if !has_single_acceptable_request_id(request.headers()) {
        request.headers_mut().remove(REQUEST_ID_HEADER);
    }
    next.run(request).await
}

fn has_single_acceptable_request_id(headers: &HeaderMap) -> bool {
    let mut values = headers.get_all(REQUEST_ID_HEADER).iter();
    matches!(
        (values.next(), values.next()),
        (Some(value), None) if is_acceptable_request_id(value.as_bytes())
    )
}
