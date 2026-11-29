import { STATUS_CODES } from "node:http";
import type { Socket } from "node:net";
import type { FastifyReply } from "fastify";

const PROBLEM_CONTENT_TYPE = "application/problem+json";
const PROBLEM_TYPE_PREFIX = "urn:ticket-desk:problem:";
const UNAUTHORIZED_STATUS = 401;
const WWW_AUTHENTICATE_CHALLENGE = "Bearer";

const CATEGORIES = {
  request_invalid: { title: "Request invalid", status: 400, detail: "the request is invalid" },
  invalid_credentials: { title: "Invalid credentials", status: 401, detail: "the email or password is wrong" },
  authorization_required: { title: "Authorization required", status: 401, detail: "a Bearer token is required" },
  authorization_invalid: { title: "Authorization invalid", status: 401, detail: "the Authorization header must be Bearer <token>" },
  customers_only: { title: "Customers only", status: 403, detail: "only customers open tickets" },
  agents_only: { title: "Agents only", status: 403, detail: "only agents can change a ticket" },
  not_found: { title: "Not found", status: 404, detail: "no route matches this request" },
  request_timeout: { title: "Request timeout", status: 408, detail: "the request was not received in time" },
  email_taken: { title: "Email taken", status: 409, detail: "that email already has an account" },
  ticket_not_open: { title: "Ticket not open", status: 409, detail: "the ticket is not in a state that allows this" },
  ticket_not_in_progress: { title: "Ticket not in progress", status: 409, detail: "the ticket is not in progress" },
  not_assignee: { title: "Not assignee", status: 403, detail: "only the assigned agent resolves it" },
  ticket_not_resolved: { title: "Ticket not resolved", status: 409, detail: "the ticket is not resolved" },
  reopen_window_passed: { title: "Reopen window passed", status: 409, detail: "the 7 day reopen window has ended" },
  ticket_closed: { title: "Ticket closed", status: 409, detail: "the ticket is closed and nothing on it changes" },
  payload_too_large: { title: "Payload too large", status: 413, detail: "the request body is larger than 65536 bytes" },
  uri_too_long: { title: "URI too long", status: 414, detail: "the request URI is longer than the server accepts" },
  unsupported_media_type: { title: "Unsupported media type", status: 415, detail: "the request content type is not supported" },
  too_many_attempts: { title: "Too many attempts", status: 429, detail: "too many failed sign ins for this email, try again later" },
  request_header_too_large: { title: "Request header too large", status: 431, detail: "the request headers are larger than the server accepts" },
  internal_error: { title: "Internal error", status: 500, detail: "internal server error" },
  shutting_down: { title: "Shutting down", status: 503, detail: "the service is stopping and takes no new requests" },
  overloaded: { title: "Overloaded", status: 503, detail: "the service is busy, retry shortly" },
} as const;

export type ProblemCategoryCode = keyof typeof CATEGORIES;

export type FieldError = {
  field: string;
  code: string;
  detail: string;
};

export type ProblemRequest = {
  code: ProblemCategoryCode;
  requestId: string;
  detail?: string;
  errors?: FieldError[];
  retryAfterSeconds?: number;
};

export type ProblemBody = {
  type: string;
  title: string;
  status: number;
  detail: string;
  code: ProblemCategoryCode;
  request_id: string;
  errors: FieldError[];
};

export const INVALID_FIELDS_DETAIL = "the request has invalid fields";

export const NOT_OBJECT_BODY_ERROR: FieldError = {
  field: "body",
  code: "not_object",
  detail: "the request body must be a JSON object",
};

const FRAMEWORK_STATUS_CATEGORIES: Partial<Record<number, ProblemCategoryCode>> = {
  400: "request_invalid",
  404: "not_found",
  413: "payload_too_large",
  414: "uri_too_long",
  415: "unsupported_media_type",
  500: "internal_error",
};

const CLIENT_ERROR_CATEGORIES: Partial<Record<string, ProblemCategoryCode>> = {
  ERR_HTTP_REQUEST_TIMEOUT: "request_timeout",
  HPE_HEADER_OVERFLOW: "request_header_too_large",
};

const FALLBACK_CLIENT_ERROR_CATEGORY: ProblemCategoryCode = "request_invalid";

export function categoryForFrameworkError(error: { statusCode?: number }): ProblemCategoryCode {
  if (error.statusCode === undefined) {
    return "internal_error";
  }
  const category = FRAMEWORK_STATUS_CATEGORIES[error.statusCode];
  if (category === undefined) {
    throw new Error(`no problem category for Fastify status ${error.statusCode}`);
  }
  return category;
}

export function categoryForClientError(error: { code?: string }): ProblemCategoryCode {
  return (error.code && CLIENT_ERROR_CATEGORIES[error.code]) || FALLBACK_CLIENT_ERROR_CATEGORY;
}

export function buildProblem(problem: ProblemRequest): ProblemBody {
  const category = CATEGORIES[problem.code];
  return {
    type: `${PROBLEM_TYPE_PREFIX}${problem.code.replaceAll("_", "-")}`,
    title: category.title,
    status: category.status,
    detail: problem.detail ?? category.detail,
    code: problem.code,
    request_id: problem.requestId,
    errors: problem.errors ?? [],
  };
}

export function writeProblem(reply: FastifyReply, problem: ProblemRequest): FastifyReply {
  const body = buildProblem(problem);
  reply.code(body.status).header("Content-Type", PROBLEM_CONTENT_TYPE);
  if (body.status === UNAUTHORIZED_STATUS) {
    reply.header("WWW-Authenticate", WWW_AUTHENTICATE_CHALLENGE);
  }
  if (problem.retryAfterSeconds !== undefined) {
    reply.header("Retry-After", String(problem.retryAfterSeconds));
  }
  return reply
    .serializer((value) => JSON.stringify(value))
    .send(body);
}

export function writeSocketProblem(socket: Socket, problem: ProblemRequest): void {
  const built = buildProblem(problem);
  const body = JSON.stringify(built);
  socket.end(
    [
      `HTTP/1.1 ${built.status} ${STATUS_CODES[built.status]}`,
      `Content-Type: ${PROBLEM_CONTENT_TYPE}`,
      `Content-Length: ${Buffer.byteLength(body)}`,
      "Connection: close",
      "",
      body,
    ].join("\r\n"),
  );
}
