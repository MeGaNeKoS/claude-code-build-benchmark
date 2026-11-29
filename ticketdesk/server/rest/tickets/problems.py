from ticketdesk.server.rest.problem import (
    NotFoundError,
    PermissionRequiredError,
    ProblemError,
    ProblemFieldError,
    RequestInvalidError,
    StorageUnavailableError,
)
from ticketdesk.services.tickets.errors import (
    InvalidTicketField,
    TicketNotFound,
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
        case TicketsStorageUnavailable():
            return StorageUnavailableError()
    raise error
