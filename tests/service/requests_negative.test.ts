import { randomBytes } from "node:crypto";
import { test } from "node:test";
import {
  assertProblem,
  sendRequest,
  startServiceHarness,
  type ExpectedProblem,
  type RequestOptions,
} from "./service.harness.js";

const JSON_CONTENT_TYPE = "application/json";
const BODY_LIMIT_BYTES = 64 * 1024;
const OVERSIZED_PASSWORD_LENGTH = BODY_LIMIT_BYTES + 1;
const RANDOM_TOKEN_BYTES = 32;
const NOT_OBJECT_FIELD_ERROR = {
  field: "body",
  code: "not_object",
  detail: "the request body must be a JSON object",
};

type RefusedRequestRow = {
  name: string;
  request: RequestOptions;
  expected: ExpectedProblem;
};

const REFUSED_REQUEST_ROWS: RefusedRequestRow[] = [
  {
    name: "an unknown route answers not_found",
    request: { method: "GET", path: "/nope" },
    expected: {
      status: 404,
      code: "not_found",
      title: "Not found",
      detail: "no route matches this request",
    },
  },
  {
    name: "a body that is not JSON answers request_invalid naming the body",
    request: {
      method: "POST",
      path: "/auth/signup",
      contentType: JSON_CONTENT_TYPE,
      body: "{",
    },
    expected: {
      status: 400,
      code: "request_invalid",
      title: "Request invalid",
      detail: "the request has invalid fields",
      errors: [NOT_OBJECT_FIELD_ERROR],
    },
  },
  {
    name: "a body sent as application/xml answers unsupported_media_type",
    request: {
      method: "POST",
      path: "/auth/signup",
      contentType: "application/xml",
      body: "<user/>",
    },
    expected: {
      status: 415,
      code: "unsupported_media_type",
      title: "Unsupported media type",
      detail: "the request content type is not supported",
    },
  },
  {
    name: "a body sent as text/plain answers request_invalid naming the body",
    request: {
      method: "POST",
      path: "/auth/signup",
      contentType: "text/plain",
      body: "{}",
    },
    expected: {
      status: 400,
      code: "request_invalid",
      title: "Request invalid",
      detail: "the request has invalid fields",
      errors: [NOT_OBJECT_FIELD_ERROR],
    },
  },
  {
    name: "a JSON body over the limit answers payload_too_large",
    request: {
      method: "POST",
      path: "/auth/signup",
      contentType: JSON_CONTENT_TYPE,
      body: JSON.stringify({
        email: "customer@example.com",
        password: "x".repeat(OVERSIZED_PASSWORD_LENGTH),
      }),
    },
    expected: {
      status: 413,
      code: "payload_too_large",
      title: "Payload too large",
      detail: "the request body is larger than 65536 bytes",
    },
  },
  {
    name: "a ticket list with no token answers authorization_required",
    request: { method: "GET", path: "/tickets" },
    expected: {
      status: 401,
      code: "authorization_required",
      title: "Authorization required",
      detail: "a Bearer token is required",
    },
  },
  {
    name: "a ticket list with a Basic header answers authorization_invalid",
    request: { method: "GET", path: "/tickets", authorization: "Basic abc" },
    expected: {
      status: 401,
      code: "authorization_invalid",
      title: "Authorization invalid",
      detail: "the Authorization header must be Bearer <token>",
    },
  },
  {
    name: "a ticket list with an unknown token answers authorization_invalid",
    request: {
      method: "GET",
      path: "/tickets",
      authorization: `Bearer ${randomBytes(RANDOM_TOKEN_BYTES).toString("base64url")}`,
    },
    expected: {
      status: 401,
      code: "authorization_invalid",
      title: "Authorization invalid",
      detail: "the bearer token is unknown or has expired",
    },
  },
];

for (const row of REFUSED_REQUEST_ROWS) {
  void test(row.name, async () => {
    const service = await startServiceHarness();
    try {
      const response = await sendRequest(service.baseUrl, row.request);
      assertProblem(response, row.expected);
    } finally {
      await service.stop();
    }
  });
}
