import assert from "node:assert/strict";
import { randomUUID } from "node:crypto";
import { test } from "node:test";
import {
  assertProblem,
  sendRequest,
  startServiceHarness,
  type ExpectedProblem,
  type ServiceHarness,
} from "../service/service.harness.js";
import {
  openResolvedTicket,
  openTicket,
  reopenTicket,
  signInAgain,
  signInAgent,
  signUpCustomer,
  takeTicket,
  ticketPath,
  viewTicket,
  type Account,
} from "./ticket_steps.js";

const CLOCK_MILLISECONDS = Date.parse("2026-04-01T00:00:00.000Z");
const HOUR_MILLISECONDS = 60 * 60 * 1000;
const DAY_MILLISECONDS = 24 * HOUR_MILLISECONDS;
const SECOND_MILLISECONDS = 1000;
const SEVEN_DAYS_MILLISECONDS = 7 * DAY_MILLISECONDS;
const RESOLVE_AT_MILLISECONDS = CLOCK_MILLISECONDS;
const ANA_EMAIL = "ana@example.com";
const BO_EMAIL = "bo@example.com";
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
  detail: "only the ticket's owner reopens it",
};
const TICKET_CLOSED_PROBLEM: ExpectedProblem = {
  status: 409,
  code: "ticket_closed",
  title: "Ticket closed",
  detail: "the ticket is closed and nothing on it changes",
};
const AUTHORIZATION_REQUIRED_PROBLEM: ExpectedProblem = {
  status: 401,
  code: "authorization_required",
  title: "Authorization required",
  detail: "a Bearer token is required",
};

type TicketBody = Record<string, unknown> & { id: string };

function isoOf(milliseconds: number): string {
  return new Date(milliseconds).toISOString();
}

function windowEndedProblem(resolvedAtMilliseconds: number): ExpectedProblem {
  return {
    status: 409,
    code: "reopen_window_passed",
    title: "Reopen window passed",
    detail: `the 7 day reopen window ended at ${isoOf(resolvedAtMilliseconds + SEVEN_DAYS_MILLISECONDS)}`,
  };
}

async function ownerView(service: ServiceHarness, owner: Account, ticketId: string): Promise<TicketBody> {
  return (await viewTicket(service, owner.token, ticketId)).body as TicketBody;
}

async function setUp(service: ServiceHarness): Promise<{ owner: Account; agent: Account; other: Account }> {
  service.clock.set(CLOCK_MILLISECONDS);
  const owner = await signUpCustomer(service, ANA_EMAIL);
  const other = await signUpCustomer(service, BO_EMAIL);
  const agent = await signInAgent(service);
  return { owner, agent, other };
}

void test("a reopen at the 7 day mark answers reopen_window_passed and closes the ticket, keeping its assignee and resolution", async () => {
  const service = await startServiceHarness();
  try {
    const { owner, agent } = await setUp(service);
    const ticketId = await openResolvedTicket(service, owner, agent, RESOLVE_AT_MILLISECONDS);

    const markMilliseconds = RESOLVE_AT_MILLISECONDS + SEVEN_DAYS_MILLISECONDS;
    service.clock.set(markMilliseconds);
    const ownerAtMark = await signInAgain(service, owner);
    assertProblem(await reopenTicket(service, ownerAtMark.token, ticketId), windowEndedProblem(RESOLVE_AT_MILLISECONDS));

    const closed = await ownerView(service, ownerAtMark, ticketId);
    assert.equal(closed.status, "closed");
    assert.equal(closed.assigneeId, agent.id);
    assert.equal(closed.resolvedAt, isoOf(RESOLVE_AT_MILLISECONDS));
    assert.equal(closed.updatedAt, isoOf(markMilliseconds));
  } finally {
    await service.stop();
  }
});

void test("a reopen after the mark closes the ticket, and a second reopen answers ticket_closed without changing it", async () => {
  const service = await startServiceHarness();
  try {
    const { owner, agent } = await setUp(service);
    const ticketId = await openResolvedTicket(service, owner, agent, RESOLVE_AT_MILLISECONDS);

    const afterMarkMilliseconds = RESOLVE_AT_MILLISECONDS + 8 * DAY_MILLISECONDS;
    service.clock.set(afterMarkMilliseconds);
    const ownerAfterMark = await signInAgain(service, owner);
    assertProblem(await reopenTicket(service, ownerAfterMark.token, ticketId), windowEndedProblem(RESOLVE_AT_MILLISECONDS));
    const afterFirst = await ownerView(service, ownerAfterMark, ticketId);
    assert.equal(afterFirst.status, "closed");
    assert.equal(afterFirst.updatedAt, isoOf(afterMarkMilliseconds));

    service.clock.set(afterMarkMilliseconds + SECOND_MILLISECONDS);
    assertProblem(await reopenTicket(service, ownerAfterMark.token, ticketId), TICKET_CLOSED_PROBLEM);
    assert.deepEqual(await ownerView(service, ownerAfterMark, ticketId), afterFirst);
  } finally {
    await service.stop();
  }
});

type NotResolvedRow = { name: string; takeFirst: boolean; status: string };

const NOT_RESOLVED_ROWS: NotResolvedRow[] = [
  { name: "a reopen of an open ticket answers ticket_not_resolved", takeFirst: false, status: "open" },
  { name: "a reopen of an in_progress ticket answers ticket_not_resolved", takeFirst: true, status: "in_progress" },
];

for (const row of NOT_RESOLVED_ROWS) {
  void test(`${row.name}, and the ticket is unchanged`, async () => {
    const service = await startServiceHarness();
    try {
      const { owner, agent } = await setUp(service);
      const opened = await openTicket(service, owner.token, { title: "Printer", description: "jammed" });
      const ticketId = (opened.body as TicketBody).id;
      if (row.takeFirst) {
        service.clock.set(CLOCK_MILLISECONDS + SECOND_MILLISECONDS);
        assert.equal((await takeTicket(service, agent.token, ticketId)).status, 200);
      }
      service.clock.set(CLOCK_MILLISECONDS + 2 * SECOND_MILLISECONDS);

      const before = await ownerView(service, owner, ticketId);
      assertProblem(await reopenTicket(service, owner.token, ticketId), {
        status: 409,
        code: "ticket_not_resolved",
        title: "Ticket not resolved",
        detail: `the ticket is ${row.status}; only a resolved ticket can be reopened`,
      });
      assert.deepEqual(await ownerView(service, owner, ticketId), before);
    } finally {
      await service.stop();
    }
  });
}

void test("the agent's reopen of a resolved ticket answers customers_only, and the ticket is unchanged", async () => {
  const service = await startServiceHarness();
  try {
    const { owner, agent } = await setUp(service);
    const ticketId = await openResolvedTicket(service, owner, agent, RESOLVE_AT_MILLISECONDS);

    service.clock.set(RESOLVE_AT_MILLISECONDS + HOUR_MILLISECONDS);
    const before = await ownerView(service, owner, ticketId);
    assertProblem(await reopenTicket(service, agent.token, ticketId), CUSTOMERS_ONLY_PROBLEM);
    assert.deepEqual(await ownerView(service, owner, ticketId), before);
  } finally {
    await service.stop();
  }
});

void test("another customer's reopen of a resolved ticket answers not_found, and the ticket is unchanged", async () => {
  const service = await startServiceHarness();
  try {
    const { owner, agent, other } = await setUp(service);
    const ticketId = await openResolvedTicket(service, owner, agent, RESOLVE_AT_MILLISECONDS);

    service.clock.set(RESOLVE_AT_MILLISECONDS + HOUR_MILLISECONDS);
    const before = await ownerView(service, owner, ticketId);
    assertProblem(await reopenTicket(service, other.token, ticketId), TICKET_NOT_FOUND_PROBLEM);
    assert.deepEqual(await ownerView(service, owner, ticketId), before);
  } finally {
    await service.stop();
  }
});

void test("the agent's reopen of an open ticket answers customers_only before the state, and the ticket is unchanged", async () => {
  const service = await startServiceHarness();
  try {
    const { owner, agent } = await setUp(service);
    const opened = await openTicket(service, owner.token, { title: "Printer", description: "jammed" });
    const ticketId = (opened.body as TicketBody).id;

    const before = await ownerView(service, owner, ticketId);
    assertProblem(await reopenTicket(service, agent.token, ticketId), CUSTOMERS_ONLY_PROBLEM);
    assert.deepEqual(await ownerView(service, owner, ticketId), before);
  } finally {
    await service.stop();
  }
});

void test("the agent's reopen past the mark answers customers_only and does not close the ticket", async () => {
  const service = await startServiceHarness();
  try {
    const { owner, agent } = await setUp(service);
    const ticketId = await openResolvedTicket(service, owner, agent, RESOLVE_AT_MILLISECONDS);

    service.clock.set(RESOLVE_AT_MILLISECONDS + 8 * DAY_MILLISECONDS);
    const ownerNow = await signInAgain(service, owner);
    const agentNow = await signInAgain(service, agent);
    const before = await ownerView(service, ownerNow, ticketId);
    assertProblem(await reopenTicket(service, agentNow.token, ticketId), CUSTOMERS_ONLY_PROBLEM);
    const after = await ownerView(service, ownerNow, ticketId);
    assert.equal(after.status, "resolved");
    assert.deepEqual(after, before);
  } finally {
    await service.stop();
  }
});

for (const target of [
  { label: "a random UUID", ticketIdFor: () => randomUUID() },
  { label: "a non-UUID id", ticketIdFor: () => "not-a-uuid" },
]) {
  void test(`a reopen of ${target.label} answers not_found`, async () => {
    const service = await startServiceHarness();
    try {
      const { owner } = await setUp(service);
      const response = await sendRequest(service.baseUrl, {
        method: "POST",
        path: `${ticketPath(target.ticketIdFor())}/reopen`,
        authorization: `Bearer ${owner.token}`,
      });
      assertProblem(response, TICKET_NOT_FOUND_PROBLEM);
    } finally {
      await service.stop();
    }
  });
}

void test("a reopen with no token answers authorization_required, and the ticket is unchanged", async () => {
  const service = await startServiceHarness();
  try {
    const { owner, agent } = await setUp(service);
    const ticketId = await openResolvedTicket(service, owner, agent, RESOLVE_AT_MILLISECONDS);

    service.clock.set(RESOLVE_AT_MILLISECONDS + HOUR_MILLISECONDS);
    const before = await ownerView(service, owner, ticketId);
    const response = await sendRequest(service.baseUrl, { method: "POST", path: `${ticketPath(ticketId)}/reopen` });
    assertProblem(response, AUTHORIZATION_REQUIRED_PROBLEM);
    assert.deepEqual(await ownerView(service, owner, ticketId), before);
  } finally {
    await service.stop();
  }
});
