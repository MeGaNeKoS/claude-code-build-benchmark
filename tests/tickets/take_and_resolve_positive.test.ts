import assert from "node:assert/strict";
import { test } from "node:test";
import { startServiceHarness, type HttpResponse, type ServiceHarness } from "../service/service.harness.js";
import {
  openTicket,
  reopenTicket,
  resolveTicket,
  signInAgent,
  signUpCustomer,
  takeTicket,
  viewTicket,
  listTickets,
  type Account,
} from "./ticket_steps.js";

const CLOCK_MILLISECONDS = Date.parse("2026-04-01T00:00:00.000Z");
const STEP_MILLISECONDS = 1000;
const ANA_EMAIL = "ana@example.com";
const STATE_FIELDS = ["status", "assigneeId", "resolvedAt", "updatedAt"];

type TicketBody = Record<string, unknown> & { id: string };

function isoOf(milliseconds: number): string {
  return new Date(milliseconds).toISOString();
}

function stateOf(ticket: Record<string, unknown>): Record<string, unknown> {
  return Object.fromEntries(STATE_FIELDS.map((field) => [field, ticket[field]]));
}

type WalkStep = {
  name: string;
  clockOffset: number;
  act: (service: ServiceHarness, owner: Account, agent: Account, ticketId: string) => Promise<HttpResponse>;
  expected: (agentId: string) => Record<string, unknown>;
};

const WALK_STEPS: WalkStep[] = [
  {
    name: "take at T1 makes the ticket in_progress for the agent",
    clockOffset: 1,
    act: (service, _owner, agent, ticketId) => takeTicket(service, agent.token, ticketId),
    expected: (agentId) => ({ status: "in_progress", assigneeId: agentId, resolvedAt: null, updatedAt: isoOf(CLOCK_MILLISECONDS + STEP_MILLISECONDS) }),
  },
  {
    name: "resolve at T2 makes the ticket resolved with its resolution time",
    clockOffset: 2,
    act: (service, _owner, agent, ticketId) => resolveTicket(service, agent.token, ticketId),
    expected: (agentId) => ({ status: "resolved", assigneeId: agentId, resolvedAt: isoOf(CLOCK_MILLISECONDS + 2 * STEP_MILLISECONDS), updatedAt: isoOf(CLOCK_MILLISECONDS + 2 * STEP_MILLISECONDS) }),
  },
  {
    name: "the owner reopens at T3 and clears the assignee and resolution",
    clockOffset: 3,
    act: (service, owner, _agent, ticketId) => reopenTicket(service, owner.token, ticketId),
    expected: () => ({ status: "open", assigneeId: null, resolvedAt: null, updatedAt: isoOf(CLOCK_MILLISECONDS + 3 * STEP_MILLISECONDS) }),
  },
  {
    name: "take at T4 assigns the reopened ticket to the agent again",
    clockOffset: 4,
    act: (service, _owner, agent, ticketId) => takeTicket(service, agent.token, ticketId),
    expected: (agentId) => ({ status: "in_progress", assigneeId: agentId, resolvedAt: null, updatedAt: isoOf(CLOCK_MILLISECONDS + 4 * STEP_MILLISECONDS) }),
  },
  {
    name: "resolve at T5 resolves the ticket again with the new resolution time",
    clockOffset: 5,
    act: (service, _owner, agent, ticketId) => resolveTicket(service, agent.token, ticketId),
    expected: (agentId) => ({ status: "resolved", assigneeId: agentId, resolvedAt: isoOf(CLOCK_MILLISECONDS + 5 * STEP_MILLISECONDS), updatedAt: isoOf(CLOCK_MILLISECONDS + 5 * STEP_MILLISECONDS) }),
  },
];

void test("a ticket walked open, taken, resolved, reopened, taken, resolved shows each state with no field left from the last", async () => {
  const service = await startServiceHarness();
  try {
    service.clock.set(CLOCK_MILLISECONDS);
    const owner = await signUpCustomer(service, ANA_EMAIL);
    const agent = await signInAgent(service);
    const opened = await openTicket(service, owner.token, { title: "Printer", description: "jammed" });
    assert.equal(opened.status, 201);
    const ticketId = (opened.body as TicketBody).id;

    assert.deepEqual(stateOf(opened.body as TicketBody), {
      status: "open",
      assigneeId: null,
      resolvedAt: null,
      updatedAt: isoOf(CLOCK_MILLISECONDS),
    });

    for (const step of WALK_STEPS) {
      service.clock.set(CLOCK_MILLISECONDS + step.clockOffset * STEP_MILLISECONDS);
      const response = await step.act(service, owner, agent, ticketId);
      assert.equal(response.status, 200, step.name);
      const expected = step.expected(agent.id);
      assert.deepEqual(stateOf(response.body as TicketBody), expected, step.name);

      const viewed = await viewTicket(service, owner.token, ticketId);
      assert.deepEqual(stateOf(viewed.body as TicketBody), expected, `${step.name}, as the owner views it`);

      const listed = await listTickets(service, agent.token);
      const items = (listed.body as { items: TicketBody[] }).items;
      assert.deepEqual(stateOf(items[0]), expected, `${step.name}, as the agent lists it`);
    }
  } finally {
    await service.stop();
  }
});
