import assert from "node:assert/strict";
import { randomUUID } from "node:crypto";
import { test } from "node:test";
import {
  assertProblem,
  sendRequest,
  startServiceHarness,
  type ExpectedProblem,
  type HttpResponse,
  type ServiceHarness,
} from "../service/service.harness.js";
import {
  addComment,
  jsonBody,
  openTicket,
  signUpCustomer,
  ticketPath,
  viewTicket,
  type Account,
} from "./ticket_steps.js";

const CLOCK_MILLISECONDS = Date.parse("2026-04-01T00:00:00.000Z");
const ANA_EMAIL = "ana@example.com";
const BO_EMAIL = "bo@example.com";
const COMMENT_BODY_MAX_LENGTH = 5000;
const TICKET_NOT_FOUND_PROBLEM: ExpectedProblem = {
  status: 404,
  code: "not_found",
  title: "Not found",
  detail: "no ticket matches this id",
};
const BODY_NOT_OBJECT_ERROR = {
  field: "body",
  code: "not_object",
  detail: "the request body must be a JSON object",
};

function invalidFieldsProblem(errors: NonNullable<ExpectedProblem["errors"]>): ExpectedProblem {
  return {
    status: 400,
    code: "request_invalid",
    title: "Request invalid",
    detail: "the request has invalid fields",
    errors,
  };
}

function withoutRequestId(response: HttpResponse): Record<string, unknown> {
  const fields = { ...(response.body as Record<string, unknown>) };
  delete fields.request_id;
  return fields;
}

async function commentsOf(service: ServiceHarness, owner: Account, ticketId: string): Promise<unknown[]> {
  const viewed = await viewTicket(service, owner.token, ticketId);
  assert.equal(viewed.status, 200);
  return (viewed.body as { comments: unknown[] }).comments;
}

async function openedTicketId(service: ServiceHarness, owner: Account): Promise<string> {
  const created = await openTicket(service, owner.token, { title: "Printer", description: "jammed" });
  assert.equal(created.status, 201);
  return (created.body as { id: string }).id;
}

type NotVisibleRow = {
  name: string;
  ticketIdFor: (owned: string) => string;
  otherCustomer: boolean;
};

const NOT_VISIBLE_ROWS: NotVisibleRow[] = [
  { name: "another customer's comment on a ticket answers not_found", ticketIdFor: (owned) => owned, otherCustomer: true },
  { name: "a comment on a random UUID answers not_found", ticketIdFor: () => randomUUID(), otherCustomer: false },
  { name: "a comment on a non-UUID id answers not_found", ticketIdFor: () => "not-a-uuid", otherCustomer: false },
];

for (const row of NOT_VISIBLE_ROWS) {
  void test(row.name, async () => {
    const service = await startServiceHarness();
    try {
      service.clock.set(CLOCK_MILLISECONDS);
      const owner = await signUpCustomer(service, ANA_EMAIL);
      const ownedTicketId = await openedTicketId(service, owner);
      const commentsBefore = await commentsOf(service, owner, ownedTicketId);
      const other = await signUpCustomer(service, BO_EMAIL);
      const commenter = row.otherCustomer ? other : owner;

      const response = await addComment(service, commenter.token, row.ticketIdFor(ownedTicketId), "hello");
      assertProblem(response, TICKET_NOT_FOUND_PROBLEM);

      const unknown = await addComment(service, commenter.token, randomUUID(), "hello");
      assert.deepEqual(withoutRequestId(response), withoutRequestId(unknown));
      assert.deepEqual(await commentsOf(service, owner, ownedTicketId), commentsBefore);
    } finally {
      await service.stop();
    }
  });
}

type FieldRuleRow = {
  name: string;
  body: string;
  errors: NonNullable<ExpectedProblem["errors"]>;
};

const FIELD_RULE_ROWS: FieldRuleRow[] = [
  {
    name: "an empty body answers request_invalid naming body",
    body: jsonBody({ body: "" }),
    errors: [{ field: "body", code: "empty", detail: "the body is empty" }],
  },
  {
    name: "a whitespace body answers request_invalid naming body",
    body: jsonBody({ body: "   " }),
    errors: [{ field: "body", code: "empty", detail: "the body is empty" }],
  },
  {
    name: "a body of 5001 characters answers request_invalid naming body",
    body: jsonBody({ body: "c".repeat(COMMENT_BODY_MAX_LENGTH + 1) }),
    errors: [
      {
        field: "body",
        code: "too_long",
        detail: `the body is longer than ${COMMENT_BODY_MAX_LENGTH} characters`,
      },
    ],
  },
  {
    name: "a missing body answers request_invalid naming body",
    body: jsonBody({}),
    errors: [{ field: "body", code: "required", detail: "body is required" }],
  },
  {
    name: "a body that is not a string answers request_invalid naming body",
    body: jsonBody({ body: 5 }),
    errors: [{ field: "body", code: "not_string", detail: "body must be a string" }],
  },
  {
    name: "a JSON array as the comment answers request_invalid naming body",
    body: jsonBody([]),
    errors: [BODY_NOT_OBJECT_ERROR],
  },
];

for (const row of FIELD_RULE_ROWS) {
  void test(row.name, async () => {
    const service = await startServiceHarness();
    try {
      service.clock.set(CLOCK_MILLISECONDS);
      const owner = await signUpCustomer(service, ANA_EMAIL);
      const ticketId = await openedTicketId(service, owner);

      const response = await sendRequest(service.baseUrl, {
        method: "POST",
        path: `${ticketPath(ticketId)}/comments`,
        authorization: `Bearer ${owner.token}`,
        contentType: "application/json",
        body: row.body,
      });
      assertProblem(response, invalidFieldsProblem(row.errors));
      assert.deepEqual(await commentsOf(service, owner, ticketId), []);
    } finally {
      await service.stop();
    }
  });
}

void test("a comment with no Authorization header answers authorization_required and stores nothing", async () => {
  const service = await startServiceHarness();
  try {
    service.clock.set(CLOCK_MILLISECONDS);
    const owner = await signUpCustomer(service, ANA_EMAIL);
    const ticketId = await openedTicketId(service, owner);

    const response = await sendRequest(service.baseUrl, {
      method: "POST",
      path: `${ticketPath(ticketId)}/comments`,
      contentType: "application/json",
      body: jsonBody({ body: "hello" }),
    });
    assertProblem(response, {
      status: 401,
      code: "authorization_required",
      title: "Authorization required",
      detail: "a Bearer token is required",
      errors: [],
    });
    assert.deepEqual(await commentsOf(service, owner, ticketId), []);
  } finally {
    await service.stop();
  }
});
