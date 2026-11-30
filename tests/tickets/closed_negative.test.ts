import assert from "node:assert/strict";
import { test } from "node:test";
import {
  assertProblem,
  startServiceHarness,
  type ExpectedProblem,
  type HttpResponse,
  type ServiceHarness,
} from "../service/service.harness.js";
import { runHousekeepingOnce } from "../service/housekeeping_steps.js";
import {
  addComment,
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
const SEVEN_DAYS_MILLISECONDS = 7 * 24 * 60 * 60 * 1000;
const ANA_EMAIL = "ana@example.com";
const LATE_NOTE = "a note after the close";
const TICKET_CLOSED_PROBLEM: ExpectedProblem = {
  status: 409,
  code: "ticket_closed",
  title: "Ticket closed",
  detail: "the ticket is closed and nothing on it changes",
};
const AGENTS_ONLY_TAKE_PROBLEM: ExpectedProblem = {
  status: 403,
  code: "agents_only",
  title: "Agents only",
  detail: "only agents take tickets",
};
const AGENTS_ONLY_RESOLVE_PROBLEM: ExpectedProblem = {
  status: 403,
  code: "agents_only",
  title: "Agents only",
  detail: "only agents resolve tickets",
};
const CUSTOMERS_ONLY_REOPEN_PROBLEM: ExpectedProblem = {
  status: 403,
  code: "customers_only",
  title: "Customers only",
  detail: "only the ticket's owner reopens it",
};

type TicketBody = Record<string, unknown> & { id: string; comments: unknown[] };
type Accounts = { owner: Account; agent: Account };
type Write = (service: ServiceHarness, token: string, ticketId: string) => Promise<HttpResponse>;

type RefusedWrite = {
  name: string;
  actor: keyof Accounts;
  write: Write;
  expected: ExpectedProblem;
};

const REOPEN: Write = (service, token, ticketId) => reopenTicket(service, token, ticketId);
const TAKE: Write = (service, token, ticketId) => takeTicket(service, token, ticketId);
const RESOLVE: Write = (service, token, ticketId) => resolveTicket(service, token, ticketId);
const COMMENT: Write = (service, token, ticketId) => addComment(service, token, ticketId, LATE_NOTE);

async function setUp(service: ServiceHarness): Promise<Accounts> {
  service.clock.set(CLOCK_MILLISECONDS);
  const owner = await signUpCustomer(service, ANA_EMAIL);
  const agent = await signInAgent(service);
  return { owner, agent };
}

async function closedByHousekeeping(service: ServiceHarness, accounts: Accounts, resolvedAt: number): Promise<{ ticketId: string; accounts: Accounts }> {
  const ticketId = await openResolvedTicket(service, accounts.owner, accounts.agent, resolvedAt);
  service.clock.set(resolvedAt + SEVEN_DAYS_MILLISECONDS);
  runHousekeepingOnce(service);
  return {
    ticketId,
    accounts: { owner: await signInAgain(service, accounts.owner), agent: await signInAgain(service, accounts.agent) },
  };
}

async function viewOf(service: ServiceHarness, owner: Account, ticketId: string): Promise<TicketBody> {
  return (await viewTicket(service, owner.token, ticketId)).body as TicketBody;
}

const CLOSED_WRITE_ROWS: RefusedWrite[] = [
  { name: "the owner's reopen of a closed ticket answers ticket_closed", actor: "owner", write: REOPEN, expected: TICKET_CLOSED_PROBLEM },
  { name: "the agent's take of a closed ticket answers ticket_closed", actor: "agent", write: TAKE, expected: TICKET_CLOSED_PROBLEM },
  { name: "the agent's resolve of a closed ticket answers ticket_closed", actor: "agent", write: RESOLVE, expected: TICKET_CLOSED_PROBLEM },
  { name: "the owner's comment on a closed ticket answers ticket_closed", actor: "owner", write: COMMENT, expected: TICKET_CLOSED_PROBLEM },
  { name: "the agent's comment on a closed ticket answers ticket_closed", actor: "agent", write: COMMENT, expected: TICKET_CLOSED_PROBLEM },
];

for (const row of CLOSED_WRITE_ROWS) {
  void test(`${row.name}, and the ticket and its comments are unchanged`, async () => {
    const service = await startServiceHarness();
    try {
      const setup = await closedByHousekeeping(service, await setUp(service), CLOCK_MILLISECONDS);
      const before = await viewOf(service, setup.accounts.owner, setup.ticketId);
      assert.equal(before.status, "closed");

      assertProblem(await row.write(service, setup.accounts[row.actor].token, setup.ticketId), row.expected);
      assert.deepEqual(await viewOf(service, setup.accounts.owner, setup.ticketId), before);
    } finally {
      await service.stop();
    }
  });
}

const ROLE_FIRST_ROWS: RefusedWrite[] = [
  { name: "the owner's take of a closed ticket answers agents_only before ticket_closed", actor: "owner", write: TAKE, expected: AGENTS_ONLY_TAKE_PROBLEM },
  { name: "the owner's resolve of a closed ticket answers agents_only before ticket_closed", actor: "owner", write: RESOLVE, expected: AGENTS_ONLY_RESOLVE_PROBLEM },
  { name: "the agent's reopen of a closed ticket answers customers_only before ticket_closed", actor: "agent", write: REOPEN, expected: CUSTOMERS_ONLY_REOPEN_PROBLEM },
];

for (const row of ROLE_FIRST_ROWS) {
  void test(`${row.name}, and the ticket is unchanged`, async () => {
    const service = await startServiceHarness();
    try {
      const setup = await closedByHousekeeping(service, await setUp(service), CLOCK_MILLISECONDS);
      const before = await viewOf(service, setup.accounts.owner, setup.ticketId);

      assertProblem(await row.write(service, setup.accounts[row.actor].token, setup.ticketId), row.expected);
      assert.deepEqual(await viewOf(service, setup.accounts.owner, setup.ticketId), before);
    } finally {
      await service.stop();
    }
  });
}

const EXPIRED_WRITE_ROWS: RefusedWrite[] = [
  { name: "the owner's comment on a ticket past its mark, before housekeeping, answers ticket_closed", actor: "owner", write: COMMENT, expected: TICKET_CLOSED_PROBLEM },
  { name: "the agent's take of a ticket past its mark, before housekeeping, answers ticket_closed", actor: "agent", write: TAKE, expected: TICKET_CLOSED_PROBLEM },
  { name: "the agent's resolve of a ticket past its mark, before housekeeping, answers ticket_closed", actor: "agent", write: RESOLVE, expected: TICKET_CLOSED_PROBLEM },
];

for (const row of EXPIRED_WRITE_ROWS) {
  void test(`${row.name}, stores nothing, and the ticket reads closed at that time`, async () => {
    const service = await startServiceHarness();
    try {
      const accounts = await setUp(service);
      const ticketId = await openResolvedTicket(service, accounts.owner, accounts.agent, CLOCK_MILLISECONDS);
      const markMilliseconds = CLOCK_MILLISECONDS + SEVEN_DAYS_MILLISECONDS;
      service.clock.set(markMilliseconds);
      const owner = await signInAgain(service, accounts.owner);
      const agent = await signInAgain(service, accounts.agent);
      const actor = row.actor === "owner" ? owner : agent;

      assertProblem(await row.write(service, actor.token, ticketId), row.expected);
      const viewed = await viewOf(service, owner, ticketId);
      assert.equal(viewed.status, "closed");
      assert.equal(viewed.updatedAt, new Date(markMilliseconds).toISOString());
      assert.deepEqual(viewed.comments, []);
    } finally {
      await service.stop();
    }
  });
}
