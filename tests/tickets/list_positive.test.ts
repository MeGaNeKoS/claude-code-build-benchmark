import assert from "node:assert/strict";
import { test } from "node:test";
import { startServiceHarness, type ServiceHarness } from "../service/service.harness.js";
import {
  listTickets,
  openTicket,
  queryOf,
  signInAgent,
  signUpCustomer,
  summaryOf,
  type Account,
} from "./ticket_steps.js";

const CLOCK_MILLISECONDS = Date.parse("2026-04-01T00:00:00.000Z");
const STEP_MILLISECONDS = 1000;
const HALF_STEP_MILLISECONDS = 500;
const ANA_EMAIL = "ana@example.com";
const BO_EMAIL = "bo@example.com";
const DESCRIPTION = "jammed";
const DEFAULT_PAGE_SIZE = 20;
const LARGEST_PAGE_SIZE = 100;
const SEEDED_TICKETS_FOR_PAGE_LIMITS = LARGEST_PAGE_SIZE + 1;
const PAGING_TICKET_COUNT = 5;
const PAGING_LIMIT = 2;
const MAX_PAGE_COUNT = 50;

type TicketBody = Record<string, unknown> & { id: string; createdAt: string };
type ListBody = { items: Record<string, unknown>[]; nextCursor: string | null };

function pageQuery(limit?: number, cursor?: string): string {
  const parameters: Record<string, string> = {};
  if (limit !== undefined) {
    parameters.limit = String(limit);
  }
  if (cursor !== undefined) {
    parameters.cursor = cursor;
  }
  return queryOf(parameters);
}

async function openAt(service: ServiceHarness, owner: Account, milliseconds: number, title: string): Promise<TicketBody> {
  service.clock.set(milliseconds);
  const created = await openTicket(service, owner.token, { title, description: DESCRIPTION });
  assert.equal(created.status, 201);
  return created.body as TicketBody;
}

function idsOf(items: Record<string, unknown>[]): string[] {
  return items.map((item) => item.id as string);
}

function newestFirst(tickets: TicketBody[]): TicketBody[] {
  return [...tickets].sort((left, right) => {
    if (left.createdAt !== right.createdAt) {
      return left.createdAt < right.createdAt ? 1 : -1;
    }
    return left.id < right.id ? 1 : -1;
  });
}

async function walkPages(
  service: ServiceHarness,
  token: string,
  limit: number,
): Promise<{ pages: Record<string, unknown>[][]; cursors: (string | null)[] }> {
  const pages: Record<string, unknown>[][] = [];
  const cursors: (string | null)[] = [];
  let cursor: string | undefined;
  do {
    const response = await listTickets(service, token, pageQuery(limit, cursor));
    assert.equal(response.status, 200);
    const body = response.body as ListBody;
    pages.push(body.items);
    cursors.push(body.nextCursor);
    assert.ok(pages.length <= MAX_PAGE_COUNT, "the walk did not end");
    cursor = body.nextCursor ?? undefined;
  } while (cursor !== undefined);
  return { pages, cursors };
}

void test("a customer lists only its own tickets, newest first, without comments", async () => {
  const service = await startServiceHarness();
  service.clock.set(CLOCK_MILLISECONDS);
  try {
    const ana = await signUpCustomer(service, ANA_EMAIL);
    const bo = await signUpCustomer(service, BO_EMAIL);
    const anaFirst = await openAt(service, ana, CLOCK_MILLISECONDS, "ana first");
    await openAt(service, bo, CLOCK_MILLISECONDS + HALF_STEP_MILLISECONDS, "bo only");
    const anaSecond = await openAt(service, ana, CLOCK_MILLISECONDS + STEP_MILLISECONDS, "ana second");

    const listed = await listTickets(service, ana.token);
    assert.equal(listed.status, 200);
    assert.deepEqual(listed.body, {
      items: [summaryOf(anaSecond), summaryOf(anaFirst)],
      nextCursor: null,
    });
  } finally {
    await service.stop();
  }
});

void test("the agent lists every customer's tickets, newest first", async () => {
  const service = await startServiceHarness();
  service.clock.set(CLOCK_MILLISECONDS);
  try {
    const ana = await signUpCustomer(service, ANA_EMAIL);
    const bo = await signUpCustomer(service, BO_EMAIL);
    const anaFirst = await openAt(service, ana, CLOCK_MILLISECONDS, "ana first");
    const boOnly = await openAt(service, bo, CLOCK_MILLISECONDS + HALF_STEP_MILLISECONDS, "bo only");
    const anaSecond = await openAt(service, ana, CLOCK_MILLISECONDS + STEP_MILLISECONDS, "ana second");

    const agent = await signInAgent(service);
    const listed = await listTickets(service, agent.token);
    assert.equal(listed.status, 200);
    assert.deepEqual(listed.body, {
      items: [anaSecond, boOnly, anaFirst].map(summaryOf),
      nextCursor: null,
    });
  } finally {
    await service.stop();
  }
});

void test("two tickets opened at the same clock time are each listed once, in id order across a page edge", async () => {
  const service = await startServiceHarness();
  service.clock.set(CLOCK_MILLISECONDS);
  try {
    const ana = await signUpCustomer(service, ANA_EMAIL);
    const first = await openAt(service, ana, CLOCK_MILLISECONDS, "same time one");
    const second = await openAt(service, ana, CLOCK_MILLISECONDS, "same time two");
    const expectedOrder = newestFirst([first, second]).map((ticket) => ticket.id);

    const { pages, cursors } = await walkPages(service, ana.token, 1);
    assert.deepEqual(
      pages.map((page) => page.length),
      [1, 1],
    );
    assert.deepEqual(pages.flatMap(idsOf), expectedOrder);
    assert.deepEqual(cursors[1], null);
  } finally {
    await service.stop();
  }
});

void test("five tickets at limit 2 come in pages of 2, 2, 1, each once, newest first", async () => {
  const service = await startServiceHarness();
  service.clock.set(CLOCK_MILLISECONDS);
  try {
    const ana = await signUpCustomer(service, ANA_EMAIL);
    const opened: TicketBody[] = [];
    for (let index = 0; index < PAGING_TICKET_COUNT; index += 1) {
      opened.push(await openAt(service, ana, CLOCK_MILLISECONDS + index * STEP_MILLISECONDS, `ticket ${index}`));
    }
    const expectedOrder = newestFirst(opened).map((ticket) => ticket.id);

    const { pages, cursors } = await walkPages(service, ana.token, PAGING_LIMIT);
    assert.deepEqual(
      pages.map((page) => page.length),
      [2, 2, 1],
    );
    assert.deepEqual(pages.flatMap(idsOf), expectedOrder);
    assert.equal(typeof cursors[0], "string");
    assert.equal(typeof cursors[1], "string");
    assert.equal(cursors[2], null);
  } finally {
    await service.stop();
  }
});

void test("with no limit a page holds 20 tickets, and limit 100 holds 100, each with a cursor", async () => {
  const service = await startServiceHarness();
  service.clock.set(CLOCK_MILLISECONDS);
  try {
    const ana = await signUpCustomer(service, ANA_EMAIL);
    const opened: TicketBody[] = [];
    for (let index = 0; index < SEEDED_TICKETS_FOR_PAGE_LIMITS; index += 1) {
      opened.push(await openAt(service, ana, CLOCK_MILLISECONDS + index * STEP_MILLISECONDS, `ticket ${index}`));
    }
    const newestOrder = newestFirst(opened).map((ticket) => ticket.id);

    const defaultPage = await listTickets(service, ana.token);
    assert.equal(defaultPage.status, 200);
    const defaultBody = defaultPage.body as ListBody;
    assert.equal(defaultBody.items.length, DEFAULT_PAGE_SIZE);
    assert.equal(typeof defaultBody.nextCursor, "string");
    assert.deepEqual(idsOf(defaultBody.items), newestOrder.slice(0, DEFAULT_PAGE_SIZE));

    const largestPage = await listTickets(service, ana.token, pageQuery(LARGEST_PAGE_SIZE));
    assert.equal(largestPage.status, 200);
    const largestBody = largestPage.body as ListBody;
    assert.equal(largestBody.items.length, LARGEST_PAGE_SIZE);
    assert.equal(typeof largestBody.nextCursor, "string");

    const lastPage = await listTickets(service, ana.token, pageQuery(LARGEST_PAGE_SIZE, largestBody.nextCursor ?? undefined));
    assert.equal(lastPage.status, 200);
    const lastBody = lastPage.body as ListBody;
    assert.deepEqual(idsOf(lastBody.items), newestOrder.slice(LARGEST_PAGE_SIZE));
    assert.equal(lastBody.nextCursor, null);
  } finally {
    await service.stop();
  }
});
