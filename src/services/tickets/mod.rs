mod model;
mod ports;
mod service;

pub use model::{
    CommentBody, CommentPage, CommentRecord, IdempotencyKey, PageCursor, TicketDescription,
    TicketId, TicketPage, TicketTitle, TicketValueError,
};
pub use ports::{TicketFuture, TicketRepository, TicketRepositoryError, TicketWriteTransaction};
pub use service::{TicketServiceError, TicketsService};

pub(crate) use model::{
    CLOSURE_WINDOW_MILLISECONDS_PUBLIC, CommentRows, NewComment, NewTicket, StoredTicketStatus,
    TicketRecord, TicketRows, TicketStatus, TicketView,
};
