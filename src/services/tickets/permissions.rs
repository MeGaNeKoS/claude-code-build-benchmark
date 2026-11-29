use crate::services::accounts::account::Role;

use super::service::OpenTicketError;

pub fn may_open_ticket(role: Role) -> Result<(), OpenTicketError> {
    match role {
        Role::Customer => Ok(()),
        Role::Agent => Err(OpenTicketError::AgentsDoNotOpenTickets),
    }
}
