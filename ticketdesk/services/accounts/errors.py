PASSWORD_TOO_SHORT = "password_too_short"
PASSWORD_TOO_LONG = "password_too_long"


class AccountsError(Exception):
    pass


class InvalidEmail(AccountsError):
    def __init__(self, detail: str) -> None:
        self.detail = detail
        super().__init__(detail)


class InvalidPassword(AccountsError):
    def __init__(self, code: str, detail: str) -> None:
        self.code = code
        self.detail = detail
        super().__init__(detail)


class EmailTaken(AccountsError):
    pass


class PasswordHashingBusy(AccountsError):
    pass


class AccountsStorageUnavailable(AccountsError):
    pass


class InvalidCredentials(AccountsError):
    pass


class SignInRateLimited(AccountsError):
    pass


class AgentEmailHeldByCustomer(AccountsError):
    pass


class InvalidSessionToken(AccountsError):
    pass
