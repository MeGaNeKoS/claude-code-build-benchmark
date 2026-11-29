use base64::Engine;
use base64::engine::general_purpose::URL_SAFE_NO_PAD;
use uuid::{Bytes, Uuid};

use crate::services::tickets::ticket::TicketId;

pub fn encode_ticket_cursor(id: TicketId) -> String {
    URL_SAFE_NO_PAD.encode(id.as_uuid().as_bytes())
}

pub fn decode_ticket_cursor(raw: &str) -> Option<TicketId> {
    let bytes = URL_SAFE_NO_PAD.decode(raw).ok()?;
    let id_bytes: Bytes = bytes.try_into().ok()?;
    Some(TicketId::from(Uuid::from_bytes(id_bytes)))
}
