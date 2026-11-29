use crate::services::accounts::account::Role;
use crate::services::accounts::actor::Actor;

use super::service::OpenTicketError;
use super::ticket::{Ticket, TicketScope};

pub fn may_open_ticket(role: Role) -> Result<(), OpenTicketError> {
    match role {
        Role::Customer => Ok(()),
        Role::Agent => Err(OpenTicketError::AgentsDoNotOpenTickets),
    }
}

pub fn ticket_scope_for(actor: &Actor) -> TicketScope {
    match actor.role {
        Role::Customer => TicketScope::OpenedBy(actor.account_id),
        Role::Agent => TicketScope::All,
    }
}

pub fn may_see_ticket(actor: &Actor, ticket: &Ticket) -> bool {
    match actor.role {
        Role::Customer => ticket.opened_by() == actor.account_id,
        Role::Agent => true,
    }
}
