use std::io::{self, Read, Write};
use std::net::{SocketAddr, TcpStream};
use std::time::Duration;

use serde_json::Value;

const RESPONSE_LIMIT: Duration = Duration::from_secs(20);
const HEAD_END: &[u8] = b"\r\n\r\n";

pub struct Response {
    status: u16,
    headers: Vec<(String, String)>,
    body: Vec<u8>,
}

impl Response {
    pub fn status(&self) -> u16 {
        self.status
    }

    pub fn header(&self, name: &str) -> Option<&str> {
        self.headers
            .iter()
            .find(|(key, _)| key == name)
            .map(|(_, value)| value.as_str())
    }

    pub fn json(&self) -> Value {
        serde_json::from_slice(&self.body).expect("the response body is JSON")
    }
}

pub struct Request<'a> {
    pub method: &'a str,
    pub path: &'a str,
    pub content_type: Option<&'a str>,
    pub body: &'a [u8],
}

pub fn send(address: SocketAddr, request: &Request) -> io::Result<Response> {
    let content_type = request
        .content_type
        .map(|content_type| ("Content-Type", content_type.as_bytes()));
    let headers: Vec<(&str, &[u8])> = content_type.into_iter().collect();
    send_bytes(
        address,
        &request_bytes(request.method, request.path, &headers, request.body),
    )
}

pub fn request_bytes(method: &str, path: &str, headers: &[(&str, &[u8])], body: &[u8]) -> Vec<u8> {
    let mut bytes = format!(
        "{method} {path} HTTP/1.1\r\nHost: test\r\nContent-Length: {}\r\nConnection: close\r\n",
        body.len()
    )
    .into_bytes();
    for (name, value) in headers {
        bytes.extend_from_slice(name.as_bytes());
        bytes.extend_from_slice(b": ");
        bytes.extend_from_slice(value);
        bytes.extend_from_slice(b"\r\n");
    }
    bytes.extend_from_slice(b"\r\n");
    bytes.extend_from_slice(body);
    bytes
}

pub fn send_bytes(address: SocketAddr, request: &[u8]) -> io::Result<Response> {
    let mut stream = TcpStream::connect(address)?;
    stream.set_read_timeout(Some(RESPONSE_LIMIT))?;
    stream.write_all(request)?;
    let mut raw = Vec::new();
    stream.read_to_end(&mut raw)?;
    parse_response(&raw)
}

pub const REQUEST_BODY_LIMIT_BYTES: usize = 64 * 1024;

pub fn json_object_of_size(object: &Value, size: usize) -> Vec<u8> {
    let mut text = object.to_string();
    text.pop();
    while text.len() + 1 < size {
        text.push(' ');
    }
    text.push('}');
    assert_eq!(text.len(), size, "the padded object is not {size} bytes");
    text.into_bytes()
}

pub fn post_json(address: SocketAddr, path: &str, body: &Value) -> io::Result<Response> {
    let payload = body.to_string();
    send(
        address,
        &Request {
            method: "POST",
            path,
            content_type: Some("application/json"),
            body: payload.as_bytes(),
        },
    )
}

pub fn query_string(pairs: &[(&str, &str)]) -> String {
    pairs
        .iter()
        .map(|(name, value)| format!("{}={}", percent_encode(name), percent_encode(value)))
        .collect::<Vec<_>>()
        .join("&")
}

fn percent_encode(text: &str) -> String {
    text.bytes()
        .map(|byte| {
            if byte.is_ascii_alphanumeric() || matches!(byte, b'-' | b'.' | b'_' | b'~') {
                char::from(byte).to_string()
            } else {
                format!("%{byte:02X}")
            }
        })
        .collect()
}

fn parse_response(raw: &[u8]) -> io::Result<Response> {
    let head_end = raw
        .windows(HEAD_END.len())
        .position(|window| window == HEAD_END)
        .ok_or_else(|| invalid_data("the response has no end of headers"))?;
    let head = std::str::from_utf8(&raw[..head_end])
        .map_err(|_| invalid_data("the response head is not UTF-8"))?;
    let mut lines = head.split("\r\n");
    let status = lines
        .next()
        .and_then(|line| line.split_whitespace().nth(1))
        .and_then(|code| code.parse().ok())
        .ok_or_else(|| invalid_data("the response has no status code"))?;
    let headers = lines
        .filter_map(|line| line.split_once(':'))
        .map(|(name, value)| (name.trim().to_ascii_lowercase(), value.trim().to_owned()))
        .collect();
    let response = Response {
        status,
        headers,
        body: raw[head_end + HEAD_END.len()..].to_vec(),
    };
    if response.header("transfer-encoding").is_some() {
        return Err(invalid_data("chunked responses are not decoded"));
    }
    Ok(response)
}

fn invalid_data(message: &str) -> io::Error {
    io::Error::new(io::ErrorKind::InvalidData, message)
}
