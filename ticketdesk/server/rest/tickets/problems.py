from ticketdesk.server.rest.problem import (
    NotFoundError,
    PermissionRequiredError,
    ProblemError,
    ProblemFieldError,
    RequestInvalidError,
    StorageUnavailableError,
    TicketClosedError,
    TicketNotInProgressError,
    TicketNotOpenError,
    TicketNotResolvedError,
)
from ticketdesk.services.tickets.errors import (
    InvalidTicketField,
    TicketClosed,
    TicketNotFound,
    TicketNotInProgress,
    TicketNotOpen,
    TicketNotResolved,
    TicketPermissionDenied,
    TicketsStorageUnavailable,
)

BODY_FIELD_PREFIX = "body."


def tickets_problem(error: Exception) -> ProblemError:
    match error:
        case InvalidTicketField():
            return RequestInvalidError(
                errors=[
                    ProblemFieldError(
                        field=BODY_FIELD_PREFIX + error.field,
                        code=error.code,
                        detail=error.detail,
                    )
                ]
            )
        case TicketNotFound():
            return NotFoundError()
        case TicketPermissionDenied():
            return PermissionRequiredError()
        case TicketNotOpen():
            return TicketNotOpenError(error.detail)
        case TicketNotInProgress():
            return TicketNotInProgressError(error.detail)
        case TicketNotResolved():
            return TicketNotResolvedError(error.detail)
        case TicketClosed():
            return TicketClosedError(error.detail)
        case TicketsStorageUnavailable():
            return StorageUnavailableError()
    raise error
