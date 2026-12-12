from fastapi.responses import JSONResponse


def problem_response(request_id: str, status: int, code: str, title: str, detail: str, errors: list | None = None, headers: dict | None = None) -> JSONResponse:
    payload = {"type": f"urn:ticket-desk:problem:{code.replace('_', '-')}", "title": title, "status": status, "detail": detail, "instance": f"/problems/{request_id}", "code": code, "request_id": request_id, "errors": errors or []}
    response_headers = {"Cache-Control": "no-store", "X-Request-ID": request_id}
    response_headers.update(headers or {})
    return JSONResponse(payload, status_code=status, media_type="application/problem+json", headers=response_headers)
