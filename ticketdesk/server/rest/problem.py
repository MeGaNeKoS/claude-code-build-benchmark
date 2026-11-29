import logging
from collections.abc import Sequence
from dataclasses import asdict, dataclass
from typing import Any, ClassVar

from fastapi.exceptions import RequestValidationError
from fastapi.responses import JSONResponse
from starlette.exceptions import HTTPException as StarletteHTTPException

PROBLEM_CONTENT_TYPE = "application/problem+json"
PROBLEM_TYPE_PREFIX = "urn:ticketdesk:problem:"
PROBLEM_INSTANCE_PREFIX = "/problems/"
REQUEST_ID_HEADER = "X-Request-ID"
UNAUTHORIZED_STATUS = 401
BEARER_CHALLENGE = "Bearer"

logger = logging.getLogger(__name__)


@dataclass(frozen=True)
class ProblemFieldError:
    field: str
    code: str
    detail: str


class ProblemError(Exception):
    code: ClassVar[str]
    title: ClassVar[str]
    status: ClassVar[int]
    default_detail: ClassVar[str]

    def __init__(self, detail: str | None = None, errors: Sequence[ProblemFieldError] = ()) -> None:
        self.detail = detail or self.default_detail
        self.errors = tuple(errors)
        super().__init__(self.detail)

    @property
    def problem_type(self) -> str:
        return PROBLEM_TYPE_PREFIX + self.code.replace("_", "-")

    def body(self, request_id: str) -> dict[str, Any]:
        return {
            "type": self.problem_type,
            "title": self.title,
            "status": self.status,
            "detail": self.detail,
            "instance": f"{PROBLEM_INSTANCE_PREFIX}{request_id}",
            "code": self.code,
            "request_id": request_id,
            "errors": [asdict(error) for error in self.errors],
        }


class RequestInvalidError(ProblemError):
    code = "request_invalid"
    title = "Request invalid"
    status = 400
    default_detail = "request is invalid"


class AuthorizationRequiredError(ProblemError):
    code = "authorization_required"
    title = "Authorization required"
    status = 401
    default_detail = "missing Authorization header"


class AuthorizationInvalidError(ProblemError):
    code = "authorization_invalid"
    title = "Authorization invalid"
    status = 401
    default_detail = "Authorization header is invalid"


class InvalidCredentialsError(ProblemError):
    code = "invalid_credentials"
    title = "Invalid credentials"
    status = 401
    default_detail = "email or password is incorrect"


class PermissionRequiredError(ProblemError):
    code = "permission_required"
    title = "Permission required"
    status = 403
    default_detail = "this action is not allowed for the signed in user"


class NotFoundError(ProblemError):
    code = "not_found"
    title = "Not found"
    status = 404
    default_detail = "requested resource was not found"


class MethodNotAllowedError(ProblemError):
    code = "method_not_allowed"
    title = "Method not allowed"
    status = 405
    default_detail = "method is not allowed for this resource"


class EmailTakenError(ProblemError):
    code = "email_taken"
    title = "Email taken"
    status = 409
    default_detail = "an account with this email already exists"


class TicketNotOpenError(ProblemError):
    code = "ticket_not_open"
    title = "Ticket not open"
    status = 409
    default_detail = "ticket is not open"


class TicketNotInProgressError(ProblemError):
    code = "ticket_not_in_progress"
    title = "Ticket not in progress"
    status = 409
    default_detail = "ticket is not in progress"


class TicketNotResolvedError(ProblemError):
    code = "ticket_not_resolved"
    title = "Ticket not resolved"
    status = 409
    default_detail = "ticket is not resolved"


class TicketClosedError(ProblemError):
    code = "ticket_closed"
    title = "Ticket closed"
    status = 409
    default_detail = "ticket is closed"


class PayloadTooLargeError(ProblemError):
    code = "payload_too_large"
    title = "Payload too large"
    status = 413
    default_detail = "request body is larger than the allowed limit"


class RateLimitedError(ProblemError):
    code = "rate_limited"
    title = "Rate limited"
    status = 429
    default_detail = "too many requests, try again later"


class InternalError(ProblemError):
    code = "internal_error"
    title = "Internal error"
    status = 500
    default_detail = "internal server error"


class ServerBusyError(ProblemError):
    code = "server_busy"
    title = "Server busy"
    status = 503
    default_detail = "server is busy, try again later"


class StorageUnavailableError(ProblemError):
    code = "storage_unavailable"
    title = "Storage unavailable"
    status = 503
    default_detail = "storage is unavailable, try again later"


CATEGORY_BY_FRAMEWORK_STATUS: dict[int, type[ProblemError]] = {
    400: RequestInvalidError,
    404: NotFoundError,
    405: MethodNotAllowedError,
}


def to_problem(error: Exception, request_id: str) -> ProblemError:
    if isinstance(error, ProblemError):
        return error
    if isinstance(error, RequestValidationError):
        return RequestInvalidError(errors=field_errors(error))
    if isinstance(error, StarletteHTTPException):
        category = CATEGORY_BY_FRAMEWORK_STATUS.get(error.status_code)
        if category is not None:
            return category()
    logger.error("unhandled error", exc_info=error, extra={"request_id": request_id})
    return InternalError()


def field_errors(error: RequestValidationError) -> list[ProblemFieldError]:
    return [
        ProblemFieldError(
            field=".".join(str(part) for part in detail["loc"]),
            code=detail["type"],
            detail=detail["msg"],
        )
        for detail in error.errors()
    ]


def problem_response(error: Exception, request_id: str) -> JSONResponse:
    problem = to_problem(error, request_id)
    headers = {"Content-Type": PROBLEM_CONTENT_TYPE, REQUEST_ID_HEADER: request_id}
    if problem.status == UNAUTHORIZED_STATUS:
        headers["WWW-Authenticate"] = BEARER_CHALLENGE
    return JSONResponse(problem.body(request_id), status_code=problem.status, headers=headers)
