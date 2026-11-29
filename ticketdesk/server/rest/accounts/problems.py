from ticketdesk.server.rest.problem import (
    AuthorizationInvalidError,
    EmailTakenError,
    InvalidCredentialsError,
    ProblemError,
    ProblemFieldError,
    RateLimitedError,
    RequestInvalidError,
    ServerBusyError,
    StorageUnavailableError,
)
from ticketdesk.services.accounts.errors import (
    AccountsStorageUnavailable,
    EmailTaken,
    InvalidCredentials,
    InvalidEmail,
    InvalidPassword,
    InvalidSessionToken,
    PasswordHashingBusy,
    SignInRateLimited,
)

EMAIL_FIELD = "body.email"
PASSWORD_FIELD = "body.password"
INVALID_EMAIL_CODE = "invalid_email"


def accounts_problem(error: Exception) -> ProblemError:
    match error:
        case InvalidEmail():
            return RequestInvalidError(
                errors=[
                    ProblemFieldError(
                        field=EMAIL_FIELD, code=INVALID_EMAIL_CODE, detail=error.detail
                    )
                ]
            )
        case InvalidPassword():
            return RequestInvalidError(
                errors=[
                    ProblemFieldError(
                        field=PASSWORD_FIELD, code=error.code, detail=error.detail
                    )
                ]
            )
        case EmailTaken():
            return EmailTakenError()
        case PasswordHashingBusy():
            return ServerBusyError()
        case AccountsStorageUnavailable():
            return StorageUnavailableError()
        case InvalidCredentials():
            return InvalidCredentialsError()
        case SignInRateLimited():
            return RateLimitedError()
        case InvalidSessionToken():
            return AuthorizationInvalidError()
    raise error
