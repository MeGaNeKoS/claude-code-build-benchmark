import assert from "node:assert/strict";
import { randomUUID } from "node:crypto";
import { test } from "node:test";
import {
  assertProblem,
  sendRequest,
  startServiceHarness,
  type ExpectedProblem,
} from "../service/service.harness.js";
import {
  listTickets,
  openTicket,
  signInAgent,
  signUpCustomer,
  viewTicket,
  type Account,
} from "./ticket_steps.js";

const CLOCK_MILLISECONDS = Date.parse("2026-04-01T00:00:00.000Z");
const SESSION_LIFETIME_MILLISECONDS = 24 * 60 * 60 * 1000;
const TICKETS_PATH = "/tickets";
const JSON_CONTENT_TYPE = "application/json";
const OWNER_EMAIL = "ana@example.com";
const OTHER_EMAIL = "bo@example.com";
const TITLE_MAX_LENGTH = 200;
const DESCRIPTION_MAX_LENGTH = 10_000;
const VALID_TITLE = "Printer";
const VALID_DESCRIPTION = "jammed";
const EMPTY_LIST = { items: [], nextCursor: null };
const TICKET_NOT_FOUND_PROBLEM: ExpectedProblem = {
  status: 404,
  code: "not_found",
  title: "Not found",
  detail: "no ticket matches this id",
};
const CUSTOMERS_ONLY_PROBLEM: ExpectedProblem = {
  status: 403,
  code: "customers_only",
  title: "Customers only",
  detail: "only customers open tickets",
  errors: [],
};
const AUTHORIZATION_REQUIRED_PROBLEM: ExpectedProblem = {
  status: 401,
  code: "authorization_required",
  title: "Authorization required",
  detail: "a Bearer token is required",
  errors: [],
};
const REJECTED_TOKEN_PROBLEM: ExpectedProblem = {
  status: 401,
  code: "authorization_invalid",
  title: "Authorization invalid",
  detail: "the bearer token is unknown or has expired",
  errors: [],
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

function withoutRequestId(body: unknown): Record<string, unknown> {
  const fields = { ...(body as Record<string, unknown>) };
  delete fields.request_id;
  return fields;
}

const TITLE_EMPTY = { field: "title", code: "empty", detail: "the title is empty" };
const TITLE_TOO_LONG = {
  field: "title",
  code: "too_long",
  detail: `the title is longer than ${TITLE_MAX_LENGTH} characters`,
};
const DESCRIPTION_EMPTY = { field: "description", code: "empty", detail: "the description is empty" };
const DESCRIPTION_TOO_LONG = {
  field: "description",
  code: "too_long",
  detail: `the description is longer than ${DESCRIPTION_MAX_LENGTH} characters`,
};
const TITLE_REQUIRED = { field: "title", code: "required", detail: "title is required" };
const DESCRIPTION_REQUIRED = { field: "description", code: "required", detail: "description is required" };

type FieldRuleRow = {
  name: string;
  body: unknown;
  errors: NonNullable<ExpectedProblem["errors"]>;
};

const FIELD_RULE_ROWS: FieldRuleRow[] = [
  { name: "an empty title answers request_invalid naming the title", body: { title: "", description: VALID_DESCRIPTION }, errors: [TITLE_EMPTY] },
  { name: "a whitespace title answers request_invalid naming the title", body: { title: "   ", description: VALID_DESCRIPTION }, errors: [TITLE_EMPTY] },
  { name: "a title of 201 characters answers request_invalid naming the title", body: { title: "t".repeat(TITLE_MAX_LENGTH + 1), description: VALID_DESCRIPTION }, errors: [TITLE_TOO_LONG] },
  { name: "an empty description answers request_invalid naming the description", body: { title: VALID_TITLE, description: "" }, errors: [DESCRIPTION_EMPTY] },
  { name: "a whitespace description answers request_invalid naming the description", body: { title: VALID_TITLE, description: "   " }, errors: [DESCRIPTION_EMPTY] },
  { name: "a description of 10001 characters answers request_invalid naming the description", body: { title: VALID_TITLE, description: "d".repeat(DESCRIPTION_MAX_LENGTH + 1) }, errors: [DESCRIPTION_TOO_LONG] },
  { name: "a missing title answers request_invalid naming the title", body: { description: VALID_DESCRIPTION }, errors: [TITLE_REQUIRED] },
  { name: "a missing description answers request_invalid naming the description", body: { title: VALID_TITLE }, errors: [DESCRIPTION_REQUIRED] },
  { name: "a missing title and description answer two field errors", body: {}, errors: [TITLE_REQUIRED, DESCRIPTION_REQUIRED] },
  { name: "a title that is not a string answers request_invalid naming the title", body: { title: 5, description: VALID_DESCRIPTION }, errors: [{ field: "title", code: "not_string", detail: "title must be a string" }] },
];

for (const row of FIELD_RULE_ROWS) {
  void test(row.name, async () => {
    const service = await startServiceHarness();
    try {
      service.clock.set(CLOCK_MILLISECONDS);
      const owner = await signUpCustomer(service, OWNER_EMAIL);

      const response = await openTicket(service, owner.token, row.body);
      assertProblem(response, invalidFieldsProblem(row.errors));
      const listed = await listTickets(service, owner.token);
      assert.deepEqual(listed.body, EMPTY_LIST);
    } finally {
      await service.stop();
    }
  });
}

void test("an agent cannot open a ticket and sees no new ticket in the list", async () => {
  const service = await startServiceHarness();
  try {
    service.clock.set(CLOCK_MILLISECONDS);
    const agent = await signInAgent(service);

    const response = await openTicket(service, agent.token, { title: VALID_TITLE, description: VALID_DESCRIPTION });
    assertProblem(response, CUSTOMERS_ONLY_PROBLEM);
    const listed = await listTickets(service, agent.token);
    assert.deepEqual(listed.body, EMPTY_LIST);
  } finally {
    await service.stop();
  }
});

type NotVisibleRow = {
  name: string;
  ticketIdFor: (owned: string) => string;
  otherCustomer: boolean;
};

const NOT_VISIBLE_ROWS: NotVisibleRow[] = [
  { name: "another customer's token on a ticket answers not_found", ticketIdFor: (owned) => owned, otherCustomer: true },
  { name: "a random UUID answers not_found", ticketIdFor: () => randomUUID(), otherCustomer: false },
  { name: "a non-UUID id answers not_found", ticketIdFor: () => "not-a-uuid", otherCustomer: false },
];

for (const row of NOT_VISIBLE_ROWS) {
  void test(row.name, async () => {
    const service = await startServiceHarness();
    try {
      service.clock.set(CLOCK_MILLISECONDS);
      const owner = await signUpCustomer(service, OWNER_EMAIL);
      const opened = await openTicket(service, owner.token, { title: VALID_TITLE, description: VALID_DESCRIPTION });
      assert.equal(opened.status, 201);
      const ownedTicketId = (opened.body as { id: string }).id;
      const other = await signUpCustomer(service, OTHER_EMAIL);
      const viewer: Account = row.otherCustomer ? other : owner;

      const ticketId = row.ticketIdFor(ownedTicketId);
      const response = await viewTicket(service, viewer.token, ticketId);
      assertProblem(response, TICKET_NOT_FOUND_PROBLEM);

      const unknown = await viewTicket(service, viewer.token, randomUUID());
      assert.deepEqual(withoutRequestId(response.body), withoutRequestId(unknown.body));
    } finally {
      await service.stop();
    }
  });
}

void test("a ticket request with no Authorization header answers authorization_required", async () => {
  const service = await startServiceHarness();
  try {
    service.clock.set(CLOCK_MILLISECONDS);
    const owner = await signUpCustomer(service, OWNER_EMAIL);
    const opened = await openTicket(service, owner.token, { title: VALID_TITLE, description: VALID_DESCRIPTION });
    const ticketId = (opened.body as { id: string }).id;

    const created = await sendRequest(service.baseUrl, {
      method: "POST",
      path: TICKETS_PATH,
      contentType: JSON_CONTENT_TYPE,
      body: JSON.stringify({ title: VALID_TITLE, description: VALID_DESCRIPTION }),
    });
    assertProblem(created, AUTHORIZATION_REQUIRED_PROBLEM);
    assertProblem(await viewTicket(service, undefined, ticketId), AUTHORIZATION_REQUIRED_PROBLEM);
  } finally {
    await service.stop();
  }
});

void test("an expired token answers authorization_invalid on open and on view", async () => {
  const service = await startServiceHarness();
  try {
    service.clock.set(CLOCK_MILLISECONDS);
    const owner = await signUpCustomer(service, OWNER_EMAIL);
    const opened = await openTicket(service, owner.token, { title: VALID_TITLE, description: VALID_DESCRIPTION });
    const ticketId = (opened.body as { id: string }).id;

    service.clock.advance(SESSION_LIFETIME_MILLISECONDS);
    assertProblem(
      await openTicket(service, owner.token, { title: VALID_TITLE, description: VALID_DESCRIPTION }),
      REJECTED_TOKEN_PROBLEM,
    );
    assertProblem(await viewTicket(service, owner.token, ticketId), REJECTED_TOKEN_PROBLEM);
  } finally {
    await service.stop();
  }
});
