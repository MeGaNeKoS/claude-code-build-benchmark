import assert from "node:assert/strict";
import { test } from "node:test";
import { startServiceHarness, type ServiceHarness } from "../service/service.harness.js";
import { addComment, openTicket, signInAgent, signUpCustomer, viewTicket, type Account } from "./ticket_steps.js";

const CLOCK_MILLISECONDS = Date.parse("2026-04-01T00:00:00.000Z");
const FIRST_COMMENT_OFFSET_MILLISECONDS = 1000;
const SECOND_COMMENT_OFFSET_MILLISECONDS = 2000;
const OWNER_EMAIL = "ana@example.com";
const TITLE_MAX_LENGTH = 200;
const DESCRIPTION_MAX_LENGTH = 10_000;
const UUID_PATTERN = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/;

type TicketBody = Record<string, unknown> & { id: string };

function isoOf(milliseconds: number): string {
  return new Date(milliseconds).toISOString();
}

function withoutKey(fields: Record<string, unknown>, key: string): Record<string, unknown> {
  const copy = { ...fields };
  delete copy[key];
  return copy;
}

function withoutComments(ticket: TicketBody): Record<string, unknown> {
  return withoutKey(ticket, "comments");
}

function commentFields(ticket: TicketBody): Record<string, unknown>[] {
  return (ticket.comments as Record<string, unknown>[]).map((comment) => withoutKey(comment, "id"));
}

async function openedBy(service: ServiceHarness, owner: Account, body: unknown): Promise<TicketBody> {
  const created = await openTicket(service, owner.token, body);
  assert.equal(created.status, 201);
  return created.body as TicketBody;
}

void test("a customer opens a trimmed ticket that a later view returns unchanged", async () => {
  const service = await startServiceHarness();
  try {
    service.clock.set(CLOCK_MILLISECONDS);
    const owner = await signUpCustomer(service, OWNER_EMAIL);

    const created = await openTicket(service, owner.token, { title: "  Printer  ", description: "  jammed  " });
    assert.equal(created.status, 201);
    const ticket = created.body as TicketBody;
    assert.match(ticket.id, UUID_PATTERN);
    assert.deepEqual(withoutId(ticket), {
      title: "Printer",
      description: "jammed",
      status: "open",
      ownerId: owner.id,
      assigneeId: null,
      createdAt: isoOf(CLOCK_MILLISECONDS),
      updatedAt: isoOf(CLOCK_MILLISECONDS),
      resolvedAt: null,
      comments: [],
    });

    const viewed = await viewTicket(service, owner.token, ticket.id);
    assert.equal(viewed.status, 200);
    assert.deepEqual(viewed.body, ticket);
  } finally {
    await service.stop();
  }
});

function withoutId(ticket: TicketBody): Record<string, unknown> {
  return withoutKey(ticket, "id");
}

const BOUNDARY_ROWS = [
  {
    name: "a title of exactly 200 characters opens",
    body: { title: "t".repeat(TITLE_MAX_LENGTH), description: "jammed" },
    field: "title",
    length: TITLE_MAX_LENGTH,
  },
  {
    name: "a description of exactly 10000 characters opens",
    body: { title: "Printer", description: "d".repeat(DESCRIPTION_MAX_LENGTH) },
    field: "description",
    length: DESCRIPTION_MAX_LENGTH,
  },
];

for (const row of BOUNDARY_ROWS) {
  void test(row.name, async () => {
    const service = await startServiceHarness();
    try {
      service.clock.set(CLOCK_MILLISECONDS);
      const owner = await signUpCustomer(service, OWNER_EMAIL);
      const created = await openTicket(service, owner.token, row.body);
      assert.equal(created.status, 201);
      assert.equal((created.body as Record<string, string>)[row.field].length, row.length);
    } finally {
      await service.stop();
    }
  });
}

void test("the owner and the agent view a ticket with its comments oldest first", async () => {
  const service = await startServiceHarness();
  try {
    service.clock.set(CLOCK_MILLISECONDS);
    const owner = await signUpCustomer(service, OWNER_EMAIL);
    const opened = await openedBy(service, owner, { title: "Printer", description: "jammed" });

    service.clock.set(CLOCK_MILLISECONDS + FIRST_COMMENT_OFFSET_MILLISECONDS);
    const first = await addComment(service, owner.token, opened.id, "first");
    assert.equal(first.status, 201);
    service.clock.set(CLOCK_MILLISECONDS + SECOND_COMMENT_OFFSET_MILLISECONDS);
    const second = await addComment(service, owner.token, opened.id, "second");
    assert.equal(second.status, 201);

    const agent = await signInAgent(service);
    const expectedSummary = {
      ...withoutComments(opened),
      updatedAt: isoOf(CLOCK_MILLISECONDS + SECOND_COMMENT_OFFSET_MILLISECONDS),
    };
    const expectedComments = [
      {
        ticketId: opened.id,
        authorId: owner.id,
        authorRole: "customer",
        body: "first",
        createdAt: isoOf(CLOCK_MILLISECONDS + FIRST_COMMENT_OFFSET_MILLISECONDS),
      },
      {
        ticketId: opened.id,
        authorId: owner.id,
        authorRole: "customer",
        body: "second",
        createdAt: isoOf(CLOCK_MILLISECONDS + SECOND_COMMENT_OFFSET_MILLISECONDS),
      },
    ];

    for (const token of [owner.token, agent.token]) {
      const viewed = await viewTicket(service, token, opened.id);
      assert.equal(viewed.status, 200);
      const ticket = viewed.body as TicketBody;
      assert.deepEqual(withoutComments(ticket), expectedSummary);
      assert.deepEqual(commentFields(ticket), expectedComments);
    }
  } finally {
    await service.stop();
  }
});
