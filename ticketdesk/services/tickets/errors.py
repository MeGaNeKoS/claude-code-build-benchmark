TITLE_FIELD = "title"
DESCRIPTION_FIELD = "description"
BODY_FIELD = "body"
EMPTY_TEXT_CODE_SUFFIX = "_empty"
TOO_LONG_TEXT_CODE_SUFFIX = "_too_long"


class TicketsError(Exception):
    pass


class InvalidTicketField(TicketsError):
    def __init__(self, field: str, code: str, detail: str) -> None:
        self.field = field
        self.code = code
        self.detail = detail
        super().__init__(detail)


class TicketNotFound(TicketsError):
    pass


class TicketPermissionDenied(TicketsError):
    pass


class TicketsStorageUnavailable(TicketsError):
    pass
