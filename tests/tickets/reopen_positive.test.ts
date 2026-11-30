import assert from "node:assert/strict";
import { test } from "node:test";
import { startServiceHarness, type ServiceHarness } from "../service/service.harness.js";
import {
  listTickets,
  openResolvedTicket,
  reopenTicket,
  resolveTicket,
  signInAgain,
  signInAgent,
  signUpCustomer,
  takeTicket,
  viewTicket,
  type Account,
} from "./ticket_steps.js";

const CLOCK_MILLISECONDS = Date.parse("2026-04-01T00:00:00.000Z");
const HOUR_MILLISECONDS = 60 * 60 * 1000;
const DAY_MILLISECONDS = 24 * HOUR_MILLISECONDS;
const SECOND_MILLISECONDS = 1000;
const RESOLVE_AT_MILLISECONDS = CLOCK_MILLISECONDS;
const SEVEN_DAYS_MILLISECONDS = 7 * DAY_MILLISECONDS;
const ANA_EMAIL = "ana@example.com";
const STATE_FIELDS = ["status", "assigneeId", "resolvedAt", "updatedAt"];

type TicketBody = Record<string, unknown> & { id: string };

function isoOf(milliseconds: number): string {
  return new Date(milliseconds).toISOString();
}

function stateOf(ticket: Record<string, unknown>): Record<string, unknown> {
  return Object.fromEntries(STATE_FIELDS.map((field) => [field, ticket[field]]));
}

async function setUp(service: ServiceHarness): Promise<{ owner: Account; agent: Account }> {
  service.clock.set(CLOCK_MILLISECONDS);
  const owner = await signUpCustomer(service, ANA_EMAIL);
  const agent = await signInAgent(service);
  return { owner, agent };
}

void test("the owner reopens a resolved ticket an hour later, and the agent can take it again", async () => {
  const service = await startServiceHarness();
  try {
    const { owner, agent } = await setUp(service);
    const ticketId = await openResolvedTicket(service, owner, agent, RESOLVE_AT_MILLISECONDS);

    const reopenAt = RESOLVE_AT_MILLISECONDS + HOUR_MILLISECONDS;
    service.clock.set(reopenAt);
    const reopened = await reopenTicket(service, owner.token, ticketId);
    assert.equal(reopened.status, 200);
    const expectedOpen = { status: "open", assigneeId: null, resolvedAt: null, updatedAt: isoOf(reopenAt) };
    assert.deepEqual(stateOf(reopened.body as TicketBody), expectedOpen);
    assert.deepEqual(stateOf((await viewTicket(service, owner.token, ticketId)).body as TicketBody), expectedOpen);

    const taken = await takeTicket(service, agent.token, ticketId);
    assert.equal(taken.status, 200);
    assert.equal((taken.body as TicketBody).assigneeId, agent.id);
    assert.equal((taken.body as TicketBody).status, "in_progress");
  } finally {
    await service.stop();
  }
});

void test("a reopen one second before the 7 day mark answers open", async () => {
  const service = await startServiceHarness();
  try {
    const { owner, agent } = await setUp(service);
    const ticketId = await openResolvedTicket(service, owner, agent, RESOLVE_AT_MILLISECONDS);

    const reopenAt = RESOLVE_AT_MILLISECONDS + SEVEN_DAYS_MILLISECONDS - SECOND_MILLISECONDS;
    service.clock.set(reopenAt);
    const ownerNow = await signInAgain(service, owner);
    const reopened = await reopenTicket(service, ownerNow.token, ticketId);
    assert.equal(reopened.status, 200);
    assert.equal((reopened.body as TicketBody).status, "open");
    assert.equal((reopened.body as TicketBody).updatedAt, isoOf(reopenAt));
  } finally {
    await service.stop();
  }
});

void test("a new resolve restarts the 7 day window, so a reopen 6 days after it answers open", async () => {
  const service = await startServiceHarness();
  try {
    const { owner, agent } = await setUp(service);
    const ticketId = await openResolvedTicket(service, owner, agent, RESOLVE_AT_MILLISECONDS);

    const firstReopenAt = RESOLVE_AT_MILLISECONDS + 6 * DAY_MILLISECONDS;
    service.clock.set(firstReopenAt);
    const ownerAtFirstReopen = await signInAgain(service, owner);
    assert.equal((await reopenTicket(service, ownerAtFirstReopen.token, ticketId)).status, 200);

    service.clock.set(firstReopenAt + SECOND_MILLISECONDS);
    const agentAtTake = await signInAgain(service, agent);
    assert.equal((await takeTicket(service, agentAtTake.token, ticketId)).status, 200);

    const secondResolveAt = firstReopenAt + HOUR_MILLISECONDS;
    service.clock.set(secondResolveAt);
    const agentAtResolve = await signInAgain(service, agent);
    const resolved = await resolveTicket(service, agentAtResolve.token, ticketId);
    assert.equal(resolved.status, 200);
    assert.equal((resolved.body as TicketBody).resolvedAt, isoOf(secondResolveAt));

    service.clock.set(secondResolveAt + 6 * DAY_MILLISECONDS);
    const ownerAtSecondReopen = await signInAgain(service, owner);
    const reopened = await reopenTicket(service, ownerAtSecondReopen.token, ticketId);
    assert.equal(reopened.status, 200);
    assert.equal((reopened.body as TicketBody).status, "open");
    assert.equal((reopened.body as TicketBody).assigneeId, null);

    const listed = await listTickets(service, ownerAtSecondReopen.token);
    assert.equal(((listed.body as { items: TicketBody[] }).items)[0].status, "open");
  } finally {
    await service.stop();
  }
});
