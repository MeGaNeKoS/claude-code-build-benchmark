# S03 HTTP contract tests

As the maintainer, I can run one command and know that every error is the documented problem+json body, request ids, the body size limit, unknown routes and methods, malformed bodies, and an unavailable database are answered as the architecture document's HTTP defaults state.

## Done when

- The HTTP contract tests pass on the built code, or each failure is filed as a defect task with its output.
- Each test observes something different with its behavior missing, as its brief states.
- The whole suite passes in one foreground run of `.venv/Scripts/python -m unittest discover -s tests -t .`.
- `ruff check .` and `mypy --strict ticketdesk` pass; each task is one signed commit.
