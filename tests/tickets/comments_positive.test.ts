import assert from "node:assert/strict";
import { test } from "node:test";
import { startServiceHarness, type ServiceHarness } from "../service/service.harness.js";
import {
  addComment,
  openTicket,
  resolveTicket,
  signInAgent,
  signUpCustomer,
  takeTicket,
  viewTicket,
  type Account,
} from "./ticket_steps.js";

const CLOCK_MILLISECONDS = Date.parse("2026-04-01T00:00:00.000Z");
const FIRST_COMMENT_OFFSET_MILLISECONDS = 1000;
const AGENT_COMMENT_OFFSET_MILLISECONDS = 2000;
const RESOLVE_OFFSET_MILLISECONDS = 3000;
const COMMENT_OFFSET_AFTER_STATE_MILLISECONDS = 4000;
const ANA_EMAIL = "ana@example.com";
const COMMENT_BODY_MAX_LENGTH = 5000;
const UUID_PATTERN = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/;

type TicketBody = Record<string, unknown> & { id: string };
type CommentBody = Record<string, unknown> & { id: string };

function isoOf(milliseconds: number): string {
  return new Date(milliseconds).toISOString();
}

function withoutKey(fields: Record<string, unknown>, key: string): Record<string, unknown> {
  const copy = { ...fields };
  delete copy[key];
  return copy;
}

async function openedTicket(service: ServiceHarness, owner: Account): Promise<TicketBody> {
  const created = await openTicket(service, owner.token, { title: "Printer", description: "jammed" });
  assert.equal(created.status, 201);
  return created.body as TicketBody;
}

function commentOf(response: { status: number; body: unknown }): CommentBody {
  assert.equal(response.status, 201);
  return response.body as CommentBody;
}

void test("the owner and the agent each comment, oldest first, and the ticket's updatedAt moves to the last comment", async () => {
  const service = await startServiceHarness();
  try {
    service.clock.set(CLOCK_MILLISECONDS);
    const owner = await signUpCustomer(service, ANA_EMAIL);
    const ticket = await openedTicket(service, owner);
    const agent = await signInAgent(service);

    service.clock.set(CLOCK_MILLISECONDS + FIRST_COMMENT_OFFSET_MILLISECONDS);
    const ownerComment = commentOf(await addComment(service, owner.token, ticket.id, "  first  "));
    assert.match(ownerComment.id, UUID_PATTERN);
    assert.deepEqual(withoutKey(ownerComment, "id"), {
      ticketId: ticket.id,
      authorId: owner.id,
      authorRole: "customer",
      body: "first",
      createdAt: isoOf(CLOCK_MILLISECONDS + FIRST_COMMENT_OFFSET_MILLISECONDS),
    });

    service.clock.set(CLOCK_MILLISECONDS + AGENT_COMMENT_OFFSET_MILLISECONDS);
    const agentComment = commentOf(await addComment(service, agent.token, ticket.id, "agent reply"));
    assert.deepEqual(withoutKey(agentComment, "id"), {
      ticketId: ticket.id,
      authorId: agent.id,
      authorRole: "agent",
      body: "agent reply",
      createdAt: isoOf(CLOCK_MILLISECONDS + AGENT_COMMENT_OFFSET_MILLISECONDS),
    });

    const viewed = await viewTicket(service, owner.token, ticket.id);
    assert.equal(viewed.status, 200);
    const body = viewed.body as TicketBody & { comments: CommentBody[] };
    assert.deepEqual(
      body.comments.map((comment) => comment.id),
      [ownerComment.id, agentComment.id],
    );
    assert.equal(body.updatedAt, isoOf(CLOCK_MILLISECONDS + AGENT_COMMENT_OFFSET_MILLISECONDS));
  } finally {
    await service.stop();
  }
});

type StateRow = {
  name: string;
  reach: (service: ServiceHarness, owner: Account, ticketId: string) => Promise<void>;
};

const STATE_ROWS: StateRow[] = [
  { name: "a comment on an open ticket leaves its status, assignee, and resolution unchanged", reach: () => Promise.resolve() },
  {
    name: "a comment on an in_progress ticket leaves its status, assignee, and resolution unchanged",
    reach: async (service, _owner, ticketId) => {
      const agent = await signInAgent(service);
      assert.equal((await takeTicket(service, agent.token, ticketId)).status, 200);
    },
  },
  {
    name: "a comment on a resolved ticket leaves its status, assignee, and resolution unchanged",
    reach: async (service, _owner, ticketId) => {
      const agent = await signInAgent(service);
      assert.equal((await takeTicket(service, agent.token, ticketId)).status, 200);
      service.clock.set(CLOCK_MILLISECONDS + RESOLVE_OFFSET_MILLISECONDS);
      assert.equal((await resolveTicket(service, agent.token, ticketId)).status, 200);
    },
  },
];

for (const row of STATE_ROWS) {
  void test(row.name, async () => {
    const service = await startServiceHarness();
    try {
      service.clock.set(CLOCK_MILLISECONDS);
      const owner = await signUpCustomer(service, ANA_EMAIL);
      const ticket = await openedTicket(service, owner);
      await row.reach(service, owner, ticket.id);
      const before = (await viewTicket(service, owner.token, ticket.id)).body as TicketBody;

      service.clock.set(CLOCK_MILLISECONDS + COMMENT_OFFSET_AFTER_STATE_MILLISECONDS);
      commentOf(await addComment(service, owner.token, ticket.id, "status note"));

      const after = (await viewTicket(service, owner.token, ticket.id)).body as TicketBody;
      assert.equal(after.status, before.status);
      assert.equal(after.assigneeId, before.assigneeId);
      assert.equal(after.resolvedAt, before.resolvedAt);
    } finally {
      await service.stop();
    }
  });
}

void test("a comment of exactly 5000 characters is accepted", async () => {
  const service = await startServiceHarness();
  try {
    service.clock.set(CLOCK_MILLISECONDS);
    const owner = await signUpCustomer(service, ANA_EMAIL);
    const ticket = await openedTicket(service, owner);
    const body = "c".repeat(COMMENT_BODY_MAX_LENGTH);

    const comment = commentOf(await addComment(service, owner.token, ticket.id, body));
    assert.equal(comment.body, body);
  } finally {
    await service.stop();
  }
});
