from ticketdesk.services.accounts.accounts import Actor, Role
from ticketdesk.services.tickets.tickets import ParticipantId, Ticket


def participant_of(actor: Actor) -> ParticipantId:
    return ParticipantId(actor.user_id)


def may_open_ticket(actor: Actor) -> bool:
    match actor.role:
        case Role.CUSTOMER:
            return True
        case Role.AGENT:
            return False


def may_see_ticket(actor: Actor, ticket: Ticket) -> bool:
    match actor.role:
        case Role.AGENT:
            return True
        case Role.CUSTOMER:
            return ticket.owner_id == participant_of(actor)


def listed_owner(actor: Actor) -> ParticipantId | None:
    match actor.role:
        case Role.AGENT:
            return None
        case Role.CUSTOMER:
            return participant_of(actor)
