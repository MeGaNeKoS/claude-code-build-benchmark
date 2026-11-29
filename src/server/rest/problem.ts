import { STATUS_CODES } from "node:http";
import type { Socket } from "node:net";
import type { FastifyReply } from "fastify";

const PROBLEM_CONTENT_TYPE = "application/problem+json";
const PROBLEM_TYPE_PREFIX = "urn:ticket-desk:problem:";
const UNAUTHORIZED_STATUS = 401;
const WWW_AUTHENTICATE_CHALLENGE = "Bearer";

const CATEGORIES = {
  request_invalid: { title: "Request invalid", status: 400, detail: "the request is invalid" },
  not_found: { title: "Not found", status: 404, detail: "no route matches this request" },
  request_timeout: { title: "Request timeout", status: 408, detail: "the request was not received in time" },
  payload_too_large: { title: "Payload too large", status: 413, detail: "the request body is larger than 65536 bytes" },
  uri_too_long: { title: "URI too long", status: 414, detail: "the request URI is longer than the server accepts" },
  unsupported_media_type: { title: "Unsupported media type", status: 415, detail: "the request content type is not supported" },
  request_header_too_large: { title: "Request header too large", status: 431, detail: "the request headers are larger than the server accepts" },
  internal_error: { title: "Internal error", status: 500, detail: "internal server error" },
  shutting_down: { title: "Shutting down", status: 503, detail: "the service is stopping and takes no new requests" },
} as const;

export type ProblemCategoryCode = keyof typeof CATEGORIES;

export type ProblemBody = {
  type: string;
  title: string;
  status: number;
  detail: string;
  code: ProblemCategoryCode;
  request_id: string;
  errors: never[];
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

export function buildProblem(code: ProblemCategoryCode, requestId: string): ProblemBody {
  const category = CATEGORIES[code];
  return {
    type: `${PROBLEM_TYPE_PREFIX}${code.replaceAll("_", "-")}`,
    title: category.title,
    status: category.status,
    detail: category.detail,
    code,
    request_id: requestId,
    errors: [],
  };
}

export function writeProblem(reply: FastifyReply, code: ProblemCategoryCode, requestId: string): FastifyReply {
  const problem = buildProblem(code, requestId);
  reply.code(problem.status).header("Content-Type", PROBLEM_CONTENT_TYPE);
  if (problem.status === UNAUTHORIZED_STATUS) {
    reply.header("WWW-Authenticate", WWW_AUTHENTICATE_CHALLENGE);
  }
  return reply
    .serializer((body) => JSON.stringify(body))
    .send(problem);
}

export function writeSocketProblem(socket: Socket, code: ProblemCategoryCode, requestId: string): void {
  const problem = buildProblem(code, requestId);
  const body = JSON.stringify(problem);
  socket.end(
    [
      `HTTP/1.1 ${problem.status} ${STATUS_CODES[problem.status]}`,
      `Content-Type: ${PROBLEM_CONTENT_TYPE}`,
      `Content-Length: ${Buffer.byteLength(body)}`,
      "Connection: close",
      "",
      body,
    ].join("\r\n"),
  );
}
