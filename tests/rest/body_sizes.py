import json

TICKET_TITLE = "Printer on fire"
TICKET_DESCRIPTION = "smoke"


def ticket_body_of_size(size: int) -> bytes:
    unpadded = json.dumps({"title": TICKET_TITLE, "description": TICKET_DESCRIPTION})
    padding = size - len(unpadded.encode("utf-8"))
    padded = json.dumps(
        {"title": TICKET_TITLE, "description": TICKET_DESCRIPTION + " " * padding}
    )
    return padded.encode("utf-8")
