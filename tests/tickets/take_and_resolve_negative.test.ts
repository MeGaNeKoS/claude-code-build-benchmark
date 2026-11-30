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
  addAgent,
  openTicket,
  resolveTicket,
  signInAgent,
  signUpCustomer,
  takeTicket,
  ticketPath,
  viewTicket,
  type Account,
} from "./ticket_steps.js";

const CLOCK_MILLISECONDS = Date.parse("2026-04-01T00:00:00.000Z");
const STEP_MILLISECONDS = 1000;
const ANA_EMAIL = "ana@example.com";
const BO_EMAIL = "bo@example.com";
const SECOND_AGENT_EMAIL = "second-agent@example.com";
const SECOND_AGENT_PASSWORD = "second-agent-password-789";
const TICKET_NOT_FOUND_PROBLEM: ExpectedProblem = {
  status: 404,
  code: "not_found",
  title: "Not found",
  detail: "no ticket matches this id",
};
const AUTHORIZATION_REQUIRED_PROBLEM: ExpectedProblem = {
  status: 401,
  code: "authorization_required",
  title: "Authorization required",
  detail: "a Bearer token is required",
};

type Action = "take" | "resolve";
type PreparedState = "open" | "in_progress" | "resolved";
type Actor = "owner" | "agent" | "second" | "other";

type Cast = {
  owner: Account;
  agent: Account;
  second: Account;
  other: Account;
};

type RefusedRow = {
  name: string;
  state: PreparedState;
  action: Action;
  actor: Actor;
  expected: ExpectedProblem;
};

function refusal(status: number, code: string, title: string, detail: string): ExpectedProblem {
  return { status, code, title, detail };
}

const TICKET_NOT_OPEN = (status: string): ExpectedProblem =>
  refusal(409, "ticket_not_open", "Ticket not open", `the ticket is ${status}; only an open ticket can be taken`);
const TICKET_NOT_IN_PROGRESS = (status: string): ExpectedProblem =>
  refusal(
    409,
    "ticket_not_in_progress",
    "Ticket not in progress",
    `the ticket is ${status}; only an in_progress ticket can be resolved`,
  );
const AGENTS_ONLY_TAKE = refusal(403, "agents_only", "Agents only", "only agents take tickets");
const AGENTS_ONLY_RESOLVE = refusal(403, "agents_only", "Agents only", "only agents resolve tickets");

const REFUSED_ROWS: RefusedRow[] = [
  { name: "a take of an in_progress ticket answers ticket_not_open", state: "in_progress", action: "take", actor: "agent", expected: TICKET_NOT_OPEN("in_progress") },
  { name: "a take of a resolved ticket answers ticket_not_open", state: "resolved", action: "take", actor: "agent", expected: TICKET_NOT_OPEN("resolved") },
  { name: "a resolve of an open ticket answers ticket_not_in_progress", state: "open", action: "resolve", actor: "agent", expected: TICKET_NOT_IN_PROGRESS("open") },
  { name: "a resolve of a resolved ticket answers ticket_not_in_progress", state: "resolved", action: "resolve", actor: "agent", expected: TICKET_NOT_IN_PROGRESS("resolved") },
  { name: "the owner's take of an open ticket answers agents_only", state: "open", action: "take", actor: "owner", expected: AGENTS_ONLY_TAKE },
  { name: "the owner's resolve of an in_progress ticket answers agents_only", state: "in_progress", action: "resolve", actor: "owner", expected: AGENTS_ONLY_RESOLVE },
  { name: "another customer's take of an open ticket answers not_found", state: "open", action: "take", actor: "other", expected: TICKET_NOT_FOUND_PROBLEM },
  { name: "another customer's resolve of an open ticket answers not_found", state: "open", action: "resolve", actor: "other", expected: TICKET_NOT_FOUND_PROBLEM },
  { name: "the owner's take of an in_progress ticket answers agents_only before the state", state: "in_progress", action: "take", actor: "owner", expected: AGENTS_ONLY_TAKE },
  { name: "a second agent's resolve of an open ticket answers ticket_not_in_progress before the assignee", state: "open", action: "resolve", actor: "second", expected: TICKET_NOT_IN_PROGRESS("open") },
];

function actorAccount(cast: Cast, actor: Actor): Account {
  return cast[actor];
}

function actionRequest(service: ServiceHarness, action: Action, token: string | undefined, ticketId: string): Promise<HttpResponse> {
  return sendRequest(service.baseUrl, {
    method: "POST",
    path: `${ticketPath(ticketId)}/${action}`,
    authorization: token === undefined ? undefined : `Bearer ${token}`,
  });
}

async function reachState(service: ServiceHarness, cast: Cast, ticketId: string, state: PreparedState): Promise<void> {
  if (state === "open") {
    return;
  }
  service.clock.set(CLOCK_MILLISECONDS + STEP_MILLISECONDS);
  assert.equal((await takeTicket(service, cast.agent.token, ticketId)).status, 200);
  if (state === "resolved") {
    service.clock.set(CLOCK_MILLISECONDS + 2 * STEP_MILLISECONDS);
    assert.equal((await resolveTicket(service, cast.agent.token, ticketId)).status, 200);
  }
}

async function castOf(service: ServiceHarness): Promise<Cast> {
  const owner = await signUpCustomer(service, ANA_EMAIL);
  const other = await signUpCustomer(service, BO_EMAIL);
  const agent = await signInAgent(service);
  const second = await addAgent(service, SECOND_AGENT_EMAIL, SECOND_AGENT_PASSWORD);
  return { owner, agent, second, other };
}

for (const row of REFUSED_ROWS) {
  void test(`${row.name}, and the ticket is unchanged`, async () => {
    const service = await startServiceHarness();
    try {
      service.clock.set(CLOCK_MILLISECONDS);
      const cast = await castOf(service);
      const opened = await openTicket(service, cast.owner.token, { title: "Printer", description: "jammed" });
      assert.equal(opened.status, 201);
      const ticketId = (opened.body as { id: string }).id;
      await reachState(service, cast, ticketId, row.state);

      const before = (await viewTicket(service, cast.owner.token, ticketId)).body;
      service.clock.set(CLOCK_MILLISECONDS + 3 * STEP_MILLISECONDS);
      const response = await actionRequest(service, row.action, actorAccount(cast, row.actor).token, ticketId);
      assertProblem(response, row.expected);

      const after = (await viewTicket(service, cast.owner.token, ticketId)).body;
      assert.deepEqual(after, before);
    } finally {
      await service.stop();
    }
  });
}

void test("a resolve by an agent who is not the assignee answers not_assignee, and the assignee's resolve then succeeds", async () => {
  const service = await startServiceHarness();
  try {
    service.clock.set(CLOCK_MILLISECONDS);
    const cast = await castOf(service);
    const opened = await openTicket(service, cast.owner.token, { title: "Printer", description: "jammed" });
    const ticketId = (opened.body as { id: string }).id;
    service.clock.set(CLOCK_MILLISECONDS + STEP_MILLISECONDS);
    assert.equal((await takeTicket(service, cast.agent.token, ticketId)).status, 200);

    const before = (await viewTicket(service, cast.owner.token, ticketId)).body;
    service.clock.set(CLOCK_MILLISECONDS + 2 * STEP_MILLISECONDS);
    assertProblem(await resolveTicket(service, cast.second.token, ticketId), {
      status: 403,
      code: "not_assignee",
      title: "Not assignee",
      detail: "only the assigned agent resolves it",
    });
    assert.deepEqual((await viewTicket(service, cast.owner.token, ticketId)).body, before);

    const resolved = await resolveTicket(service, cast.agent.token, ticketId);
    assert.equal(resolved.status, 200);
  } finally {
    await service.stop();
  }
});

for (const action of ["take", "resolve"] as const) {
  for (const target of [
    { label: "a random UUID", ticketIdFor: () => randomUUID() },
    { label: "a non-UUID id", ticketIdFor: () => "not-a-uuid" },
  ]) {
    void test(`${action} on ${target.label} answers not_found`, async () => {
      const service = await startServiceHarness();
      try {
        service.clock.set(CLOCK_MILLISECONDS);
        const cast = await castOf(service);
        assertProblem(
          await actionRequest(service, action, cast.agent.token, target.ticketIdFor()),
          TICKET_NOT_FOUND_PROBLEM,
        );
      } finally {
        await service.stop();
      }
    });
  }

  void test(`${action} with no token answers authorization_required and changes nothing`, async () => {
    const service = await startServiceHarness();
    try {
      service.clock.set(CLOCK_MILLISECONDS);
      const cast = await castOf(service);
      const opened = await openTicket(service, cast.owner.token, { title: "Printer", description: "jammed" });
      const ticketId = (opened.body as { id: string }).id;

      const before = (await viewTicket(service, cast.owner.token, ticketId)).body;
      assertProblem(await actionRequest(service, action, undefined, ticketId), AUTHORIZATION_REQUIRED_PROBLEM);
      assert.deepEqual((await viewTicket(service, cast.owner.token, ticketId)).body, before);
    } finally {
      await service.stop();
    }
  });
}
