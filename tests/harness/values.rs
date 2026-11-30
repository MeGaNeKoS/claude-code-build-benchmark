use serde_json::Value;
use time::format_description::well_known::Rfc3339;
use time::{Duration, OffsetDateTime, UtcOffset};

pub const TICKET_WINDOW: Duration = Duration::days(7);

pub fn rfc3339(time: OffsetDateTime) -> String {
    time.format(&Rfc3339).expect("format the time as RFC 3339")
}

pub fn whole_second_before_now(age: Duration) -> OffsetDateTime {
    (OffsetDateTime::now_utc() - age)
        .replace_nanosecond(0)
        .expect("zero is a valid nanosecond")
}

pub fn sorted_keys(value: &Value) -> Vec<&str> {
    let mut keys: Vec<&str> = value
        .as_object()
        .expect("the body is an object")
        .keys()
        .map(String::as_str)
        .collect();
    keys.sort_unstable();
    keys
}

pub fn parse_utc(text: &str) -> OffsetDateTime {
    let parsed = OffsetDateTime::parse(text, &Rfc3339)
        .unwrap_or_else(|error| panic!("`{text}` is not RFC 3339: {error}"));
    assert_eq!(parsed.offset(), UtcOffset::UTC, "`{text}` is not UTC");
    parsed
}

pub fn without_request_fields(body: &Value) -> Value {
    let mut trimmed = body.clone();
    let object = trimmed
        .as_object_mut()
        .expect("the problem body is an object");
    object.remove("request_id");
    object.remove("instance");
    trimmed
}
