# E01 Service foundation

The service starts from environment config, keeps its data in one SQLite file, and answers every request as JSON, every error as problem+json.

Decision: FastAPI on uvicorn in a venv built from the installed CPython 3.11.9; stdlib `sqlite3` with numbered SQL migrations applied at startup; one `build_app(config, clock)` wires everything; RFC 9457 errors from one formatter in `server/rest`.
