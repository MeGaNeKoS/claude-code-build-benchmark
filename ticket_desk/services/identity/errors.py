class IdentityError(Exception):
    code = "identity_error"


class InvalidCredentials(IdentityError):
    code = "invalid_credentials"


class AccountUnavailable(IdentityError):
    code = "account_unavailable"


class SessionInvalid(IdentityError):
    code = "authorization_invalid"


class SessionMissing(IdentityError):
    code = "authorization_required"


class InvalidInput(IdentityError):
    code = "request_invalid"
