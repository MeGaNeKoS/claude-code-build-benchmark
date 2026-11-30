import { test } from "node:test";
import { assertProblem, startServiceHarness, type ExpectedProblem } from "../service/service.harness.js";
import { listTickets, queryOf, signUpCustomer } from "./ticket_steps.js";

const ANA_EMAIL = "ana@example.com";
const LIMIT_OUT_OF_RANGE_DETAIL = "limit must be from 1 to 100";
const LIMIT_NOT_WHOLE_NUMBER_DETAIL = "limit must be a whole number";
const CURSOR_INVALID_DETAIL = "cursor is not a position from a previous page";

function encodedCursor(value: unknown): string {
  return Buffer.from(JSON.stringify(value), "utf8").toString("base64url");
}

function invalidFieldsProblem(errors: NonNullable<ExpectedProblem["errors"]>): ExpectedProblem {
  return {
    status: 400,
    code: "request_invalid",
    title: "Request invalid",
    detail: "the request has invalid fields",
    errors,
  };
}

type BadQueryRow = {
  name: string;
  query: string;
  errors: NonNullable<ExpectedProblem["errors"]>;
};

const BAD_QUERY_ROWS: BadQueryRow[] = [
  {
    name: "limit 0 answers request_invalid naming limit",
    query: queryOf({ limit: "0" }),
    errors: [{ field: "limit", code: "out_of_range", detail: LIMIT_OUT_OF_RANGE_DETAIL }],
  },
  {
    name: "limit 101 answers request_invalid naming limit",
    query: queryOf({ limit: "101" }),
    errors: [{ field: "limit", code: "out_of_range", detail: LIMIT_OUT_OF_RANGE_DETAIL }],
  },
  {
    name: "limit abc answers request_invalid naming limit",
    query: queryOf({ limit: "abc" }),
    errors: [{ field: "limit", code: "not_whole_number", detail: LIMIT_NOT_WHOLE_NUMBER_DETAIL }],
  },
  {
    name: "limit -1 answers request_invalid naming limit",
    query: queryOf({ limit: "-1" }),
    errors: [{ field: "limit", code: "not_whole_number", detail: LIMIT_NOT_WHOLE_NUMBER_DETAIL }],
  },
  {
    name: "limit 1.5 answers request_invalid naming limit",
    query: queryOf({ limit: "1.5" }),
    errors: [{ field: "limit", code: "not_whole_number", detail: LIMIT_NOT_WHOLE_NUMBER_DETAIL }],
  },
  {
    name: "a cursor that is not base64url JSON answers request_invalid naming cursor",
    query: queryOf({ cursor: "not-a-cursor" }),
    errors: [{ field: "cursor", code: "invalid_cursor", detail: CURSOR_INVALID_DETAIL }],
  },
  {
    name: "a cursor with a negative createdAt answers request_invalid naming cursor",
    query: queryOf({ cursor: encodedCursor({ createdAt: -1, id: "x" }) }),
    errors: [{ field: "cursor", code: "invalid_cursor", detail: CURSOR_INVALID_DETAIL }],
  },
  {
    name: "a cursor without an id answers request_invalid naming cursor",
    query: queryOf({ cursor: encodedCursor({ createdAt: 1 }) }),
    errors: [{ field: "cursor", code: "invalid_cursor", detail: CURSOR_INVALID_DETAIL }],
  },
];

for (const row of BAD_QUERY_ROWS) {
  void test(row.name, async () => {
    const service = await startServiceHarness();
    try {
      const ana = await signUpCustomer(service, ANA_EMAIL);
      const response = await listTickets(service, ana.token, row.query);
      assertProblem(response, invalidFieldsProblem(row.errors));
    } finally {
      await service.stop();
    }
  });
}
