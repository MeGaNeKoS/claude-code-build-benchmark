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
  addAgent,
  addComment,
  openResolvedTicket,
  openTicket,
  reopenTicket,
  resolveTicket,
  signInAgain,
  signInAgent,
  signUpCustomer,
  takeTicket,
  viewTicket,
  type Account,
} from "./ticket_steps.js";

const REPETITIONS = 20;
const CLOCK_MILLISECONDS = Date.parse("2026-04-01T00:00:00.000Z");
const DAY_MILLISECONDS = 24 * 60 * 60 * 1000;
const SEVEN_DAYS_MILLISECONDS = 7 * DAY_MILLISECONDS;
const REPETITION_SPACING_MILLISECONDS = 8 * DAY_MILLISECONDS;
const CREATED_STATUS = 201;
const OK_STATUS = 200;
const ANA_EMAIL = "ana@example.com";
const SECOND_AGENT_EMAIL = "second.agent@example.com";
const SECOND_AGENT_PASSWORD = "second-agent-password-123";
const LATE_NOTE = "a note after the close";
const CUSTOMER_NOTES = ["first note", "second note", "third note"];

const TICKET_NOT_OPEN_IN_PROGRESS: ExpectedProblem = {
  status: 409,
  code: "ticket_not_open",
  title: "Ticket not open",
  detail: "the ticket is in_progress; only an open ticket can be taken",
};
const TICKET_NOT_OPEN_RESOLVED: ExpectedProblem = {
  status: 409,
  code: "ticket_not_open",
  title: "Ticket not open",
  detail: "the ticket is resolved; only an open ticket can be taken",
};
const TICKET_NOT_RESOLVED_IN_PROGRESS: ExpectedProblem = {
  status: 409,
  code: "ticket_not_resolved",
  title: "Ticket not resolved",
  detail: "the ticket is in_progress; only a resolved ticket can be reopened",
};
const TICKET_CLOSED: ExpectedProblem = {
  status: 409,
  code: "ticket_closed",
  title: "Ticket closed",
  detail: "the ticket is closed and nothing on it changes",
};

type CommentBody = { body: string; authorRole: string; createdAt: string };
type TicketView = {
  status: string;
  assigneeId: string | null;
  resolvedAt: string | null;
  updatedAt: string;
  comments: CommentBody[];
};
type Accounts = { owner: Account; agent: Account };

function isoOf(milliseconds: number): string {
  return new Date(milliseconds).toISOString();
}

function tally(labels: string[]): Record<string, number> {
  return labels.reduce<Record<string, number>>(
    (counts, label) => ({ ...counts, [label]: (counts[label] ?? 0) + 1 }),
    {},
  );
}

async function setUp(service: ServiceHarness): Promise<Accounts> {
  service.clock.set(CLOCK_MILLISECONDS);
  const owner = await signUpCustomer(service, ANA_EMAIL);
  const agent = await signInAgent(service);
  return { owner, agent };
}

async function freshOpenTicket(service: ServiceHarness, owner: Account): Promise<string> {
  const opened = await openTicket(service, owner.token, { title: "Printer", description: "jammed" });
  assert.equal(opened.status, CREATED_STATUS);
  return (opened.body as { id: string }).id;
}

async function freshInProgressTicket(service: ServiceHarness, accounts: Accounts): Promise<string> {
  const ticketId = await freshOpenTicket(service, accounts.owner);
  assert.equal((await takeTicket(service, accounts.agent.token, ticketId)).status, OK_STATUS);
  return ticketId;
}

async function freshResolvedTicket(service: ServiceHarness, accounts: Accounts): Promise<string> {
  const ticketId = await freshInProgressTicket(service, accounts);
  assert.equal((await resolveTicket(service, accounts.agent.token, ticketId)).status, OK_STATUS);
  return ticketId;
}

async function readTicket(service: ServiceHarness, token: string, ticketId: string): Promise<TicketView> {
  const viewed = await viewTicket(service, token, ticketId);
  assert.equal(viewed.status, OK_STATUS);
  return viewed.body as TicketView;
}

function oneTakeWonIndex(responses: HttpResponse[]): number {
  const winnerIndex = responses.findIndex((response) => response.status === OK_STATUS);
  assert.notEqual(winnerIndex, -1, "one of the two takes must succeed");
  assertProblem(responses[1 - winnerIndex], TICKET_NOT_OPEN_IN_PROGRESS);
  return winnerIndex;
}

void test("two agents taking one open ticket together leave one 200 and one ticket_not_open, and the assignee is the winner", async (context) => {
  const service = await startServiceHarness();
  try {
    const { owner, agent } = await setUp(service);
    const second = await addAgent(service, SECOND_AGENT_EMAIL, SECOND_AGENT_PASSWORD);
    const agents = [agent, second];
    const landings: string[] = [];
    for (let repetition = 0; repetition < REPETITIONS; repetition += 1) {
      const ticketId = await freshOpenTicket(service, owner);
      const responses = await Promise.all(agents.map((taker) => takeTicket(service, taker.token, ticketId)));
      const winnerIndex = oneTakeWonIndex(responses);
      const ticket = await readTicket(service, owner.token, ticketId);
      assert.equal(ticket.status, "in_progress");
      assert.equal(ticket.assigneeId, agents[winnerIndex].id);
      landings.push(winnerIndex === 0 ? "first request took it" : "second request took it");
    }
    context.diagnostic(`landings over ${REPETITIONS} repetitions: ${JSON.stringify(tally(landings))}`);
  } finally {
    await service.stop();
  }
});

void test("one agent taking one open ticket with two requests together leaves one 200 and one ticket_not_open", async (context) => {
  const service = await startServiceHarness();
  try {
    const { owner, agent } = await setUp(service);
    const landings: string[] = [];
    for (let repetition = 0; repetition < REPETITIONS; repetition += 1) {
      const ticketId = await freshOpenTicket(service, owner);
      const responses = await Promise.all([
        takeTicket(service, agent.token, ticketId),
        takeTicket(service, agent.token, ticketId),
      ]);
      const winnerIndex = oneTakeWonIndex(responses);
      const ticket = await readTicket(service, owner.token, ticketId);
      assert.equal(ticket.status, "in_progress");
      assert.equal(ticket.assigneeId, agent.id);
      landings.push(winnerIndex === 0 ? "first request took it" : "second request took it");
    }
    context.diagnostic(`landings over ${REPETITIONS} repetitions: ${JSON.stringify(tally(landings))}`);
  } finally {
    await service.stop();
  }
});

void test("the assignee's resolve and the owner's reopen together on an in_progress ticket end in one of the two orders", async (context) => {
  const service = await startServiceHarness();
  try {
    const accounts = await setUp(service);
    const landings: string[] = [];
    for (let repetition = 0; repetition < REPETITIONS; repetition += 1) {
      const ticketId = await freshInProgressTicket(service, accounts);
      const [resolved, reopened] = await Promise.all([
        resolveTicket(service, accounts.agent.token, ticketId),
        reopenTicket(service, accounts.owner.token, ticketId),
      ]);
      const ticket = await readTicket(service, accounts.owner.token, ticketId);
      if (reopened.status === OK_STATUS) {
        assert.equal(resolved.status, OK_STATUS);
        assert.equal(ticket.status, "open");
        assert.equal(ticket.assigneeId, null);
        assert.equal(ticket.resolvedAt, null);
        landings.push("resolve first");
      } else {
        assertProblem(reopened, TICKET_NOT_RESOLVED_IN_PROGRESS);
        assert.equal(resolved.status, OK_STATUS);
        assert.equal(ticket.status, "resolved");
        assert.equal(ticket.assigneeId, accounts.agent.id);
        assert.equal(ticket.resolvedAt, isoOf(CLOCK_MILLISECONDS));
        landings.push("reopen first");
      }
    }
    context.diagnostic(`landings over ${REPETITIONS} repetitions: ${JSON.stringify(tally(landings))}`);
  } finally {
    await service.stop();
  }
});

void test("the owner's reopen and an agent's take together on a resolved ticket end in one of the two orders", async (context) => {
  const service = await startServiceHarness();
  try {
    const accounts = await setUp(service);
    const landings: string[] = [];
    for (let repetition = 0; repetition < REPETITIONS; repetition += 1) {
      const ticketId = await freshResolvedTicket(service, accounts);
      const [reopened, taken] = await Promise.all([
        reopenTicket(service, accounts.owner.token, ticketId),
        takeTicket(service, accounts.agent.token, ticketId),
      ]);
      const ticket = await readTicket(service, accounts.owner.token, ticketId);
      if (taken.status === OK_STATUS) {
        assert.equal(reopened.status, OK_STATUS);
        assert.equal(ticket.status, "in_progress");
        assert.equal(ticket.assigneeId, accounts.agent.id);
        landings.push("reopen first");
      } else {
        assertProblem(taken, TICKET_NOT_OPEN_RESOLVED);
        assert.equal(reopened.status, OK_STATUS);
        assert.equal(ticket.status, "open");
        assert.equal(ticket.assigneeId, null);
        landings.push("take first");
      }
    }
    context.diagnostic(`landings over ${REPETITIONS} repetitions: ${JSON.stringify(tally(landings))}`);
  } finally {
    await service.stop();
  }
});

void test("three owner comments and the assignee's resolve together keep every comment once and set updatedAt to the latest time", async () => {
  const service = await startServiceHarness();
  try {
    const accounts = await setUp(service);
    for (let repetition = 0; repetition < REPETITIONS; repetition += 1) {
      const ticketId = await freshInProgressTicket(service, accounts);
      const responses = await Promise.all([
        ...CUSTOMER_NOTES.map((note) => addComment(service, accounts.owner.token, ticketId, note)),
        resolveTicket(service, accounts.agent.token, ticketId),
      ]);
      assert.deepEqual(
        responses.map((response) => response.status),
        [CREATED_STATUS, CREATED_STATUS, CREATED_STATUS, OK_STATUS],
      );
      const ticket = await readTicket(service, accounts.owner.token, ticketId);
      assert.equal(ticket.status, "resolved");
      assert.deepEqual(ticket.comments.map((comment) => comment.body).sort(), [...CUSTOMER_NOTES].sort());
      const latestMilliseconds = Math.max(
        Date.parse(ticket.resolvedAt ?? ""),
        ...ticket.comments.map((comment) => Date.parse(comment.createdAt)),
      );
      assert.equal(ticket.updatedAt, isoOf(latestMilliseconds));
    }
  } finally {
    await service.stop();
  }
});

void test("an owner comment, an agent take, and an agent resolve together at the 7 day mark are each refused ticket_closed and store nothing", async () => {
  const service = await startServiceHarness();
  try {
    const accounts = await setUp(service);
    for (let repetition = 0; repetition < REPETITIONS; repetition += 1) {
      const resolvedAtMilliseconds = CLOCK_MILLISECONDS + repetition * REPETITION_SPACING_MILLISECONDS;
      service.clock.set(resolvedAtMilliseconds);
      const fresh = { owner: await signInAgain(service, accounts.owner), agent: await signInAgain(service, accounts.agent) };
      const ticketId = await openResolvedTicket(service, fresh.owner, fresh.agent, resolvedAtMilliseconds);

      service.clock.set(resolvedAtMilliseconds + SEVEN_DAYS_MILLISECONDS);
      const atMark = { owner: await signInAgain(service, fresh.owner), agent: await signInAgain(service, fresh.agent) };
      const responses = await Promise.all([
        addComment(service, atMark.owner.token, ticketId, LATE_NOTE),
        takeTicket(service, atMark.agent.token, ticketId),
        resolveTicket(service, atMark.agent.token, ticketId),
      ]);
      responses.forEach((response) => assertProblem(response, TICKET_CLOSED));
      const ticket = await readTicket(service, atMark.owner.token, ticketId);
      assert.equal(ticket.status, "closed");
      assert.deepEqual(ticket.comments, []);
    }
  } finally {
    await service.stop();
  }
});

void test("an owner comment in flight while housekeeping closes its expired ticket is refused ticket_closed and stores nothing", async () => {
  const service = await startServiceHarness();
  try {
    const accounts = await setUp(service);
    for (let repetition = 0; repetition < REPETITIONS; repetition += 1) {
      const resolvedAtMilliseconds = CLOCK_MILLISECONDS + repetition * REPETITION_SPACING_MILLISECONDS;
      service.clock.set(resolvedAtMilliseconds);
      const fresh = { owner: await signInAgain(service, accounts.owner), agent: await signInAgain(service, accounts.agent) };
      const ticketId = await openResolvedTicket(service, fresh.owner, fresh.agent, resolvedAtMilliseconds);
      const untouchedId = await openResolvedTicket(service, fresh.owner, fresh.agent, resolvedAtMilliseconds);

      service.clock.set(resolvedAtMilliseconds + SEVEN_DAYS_MILLISECONDS);
      const ownerAtMark = await signInAgain(service, fresh.owner);
      const pendingComment = addComment(service, ownerAtMark.token, ticketId, LATE_NOTE);
      runHousekeepingOnce(service);
      assertProblem(await pendingComment, TICKET_CLOSED);
      const ticket = await readTicket(service, ownerAtMark.token, ticketId);
      assert.equal(ticket.status, "closed");
      assert.equal(ticket.updatedAt, isoOf(resolvedAtMilliseconds + SEVEN_DAYS_MILLISECONDS));
      assert.deepEqual(ticket.comments, []);
      const untouched = await readTicket(service, ownerAtMark.token, untouchedId);
      assert.equal(untouched.status, "closed");
    }
  } finally {
    await service.stop();
  }
});
