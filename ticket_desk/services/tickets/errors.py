class TicketError(Exception):
    code = "ticket_error"


class TicketNotFound(TicketError):
    code = "ticket_not_found"


class TicketInvalid(TicketError):
    code = "request_invalid"


class TicketForbidden(TicketError):
    code = "permission_required"


class TicketConflict(TicketError):
    def __init__(self, code: str = "idempotency_conflict"):
        self.code = code


class TicketClosed(TicketError):
    code = "ticket_closed"


class TicketRowInvalid(Exception):
    pass
