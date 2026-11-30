import assert from "node:assert/strict";
import { test } from "node:test";
import { startServiceHarness, type ServiceHarness } from "../service/service.harness.js";
import { runHousekeepingOnce } from "../service/housekeeping_steps.js";
import {
  listTickets,
  openResolvedTicket,
  signInAgain,
  signInAgent,
  signUpCustomer,
  viewTicket,
  type Account,
} from "./ticket_steps.js";

const CLOCK_MILLISECONDS = Date.parse("2026-04-01T00:00:00.000Z");
const SEVEN_DAYS_MILLISECONDS = 7 * 24 * 60 * 60 * 1000;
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

void test("a resolved ticket closes at its 7 day mark with no request, keeping its assignee and resolution", async () => {
  const service = await startServiceHarness();
  try {
    const { owner, agent } = await setUp(service);
    const resolvedAt = CLOCK_MILLISECONDS;
    const ticketId = await openResolvedTicket(service, owner, agent, resolvedAt);

    const markMilliseconds = resolvedAt + SEVEN_DAYS_MILLISECONDS;
    service.clock.set(markMilliseconds);
    runHousekeepingOnce(service);

    const ownerNow = await signInAgain(service, owner);
    const agentNow = await signInAgain(service, agent);
    const expected = {
      status: "closed",
      assigneeId: agent.id,
      resolvedAt: isoOf(resolvedAt),
      updatedAt: isoOf(markMilliseconds),
    };
    const viewed = await viewTicket(service, ownerNow.token, ticketId);
    assert.deepEqual(stateOf(viewed.body as TicketBody), expected);

    const listed = await listTickets(service, agentNow.token);
    const items = (listed.body as { items: TicketBody[] }).items;
    assert.deepEqual(stateOf(items[0]), expected);
  } finally {
    await service.stop();
  }
});

void test("a closed ticket still reads for the owner and the agent and shows in both lists", async () => {
  const service = await startServiceHarness();
  try {
    const { owner, agent } = await setUp(service);
    const ticketId = await openResolvedTicket(service, owner, agent, CLOCK_MILLISECONDS);

    service.clock.set(CLOCK_MILLISECONDS + SEVEN_DAYS_MILLISECONDS);
    runHousekeepingOnce(service);
    const ownerNow = await signInAgain(service, owner);
    const agentNow = await signInAgain(service, agent);

    for (const token of [ownerNow.token, agentNow.token]) {
      const viewed = await viewTicket(service, token, ticketId);
      assert.equal(viewed.status, 200);
      assert.equal((viewed.body as TicketBody).status, "closed");
    }
    for (const token of [ownerNow.token, agentNow.token]) {
      const listed = await listTickets(service, token);
      assert.equal(listed.status, 200);
      const items = (listed.body as { items: TicketBody[] }).items;
      assert.equal(items.find((item) => item.id === ticketId)?.status, "closed");
    }
  } finally {
    await service.stop();
  }
});
