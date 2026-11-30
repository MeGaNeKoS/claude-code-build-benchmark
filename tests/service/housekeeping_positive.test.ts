import assert from "node:assert/strict";
import { test } from "node:test";
import { openDatabase } from "../../src/infrastructure/database/database.js";
import { AGENT_CREDENTIALS, startServiceHarness, type ServiceHarness } from "./service.harness.js";
import {
  housekeepingLines,
  runHousekeepingOnce,
  setResolvedAt,
  sessionTokenHashes,
  sha256Hex,
  ticketStatusCount,
} from "./housekeeping_steps.js";
import { databasePathIn, postJson, startProgramProcess, waitUntil, withTemporaryDirectory, type ProgramProcess } from "./program.process.js";
import { bearer, openTicket, signUpAndSignIn, tokenOf } from "../accounts/account_steps.js";
import {
  openResolvedTicket,
  openTicket as openTicketOver,
  signInAgain,
  signInAgent,
  signUpCustomer,
  takeTicket,
  viewTicket,
  listTickets,
  type Account,
} from "../tickets/ticket_steps.js";

const CLOCK_MILLISECONDS = Date.parse("2026-04-01T00:00:00.000Z");
const HOUR_MILLISECONDS = 60 * 60 * 1000;
const DAY_MILLISECONDS = 24 * HOUR_MILLISECONDS;
const SEVEN_DAYS_MILLISECONDS = 7 * DAY_MILLISECONDS;
const SESSION_LIFETIME_MILLISECONDS = DAY_MILLISECONDS;
const SECOND_MILLISECONDS = 1000;
const CLOSE_BATCH_SIZE = 100;
const HOUSEKEEPING_INTERVAL_MILLISECONDS = 60_000;
const HOUSEKEEPING_MARGIN_MILLISECONDS = 15_000;
const STARTUP_DEADLINE_MILLISECONDS = 20_000;
const RESOLVE_STEP_MILLISECONDS = 1000;
const ANA_EMAIL = "ana@example.com";
const ANA_PASSWORD = "ana-password-123";
const SIGN_IN_PATH = "/auth/signin";
const TICKETS_PATH = "/tickets";

type TicketBody = Record<string, unknown> & { id: string };

function isoOf(milliseconds: number): string {
  return new Date(milliseconds).toISOString();
}

async function setUp(service: ServiceHarness): Promise<{ owner: Account; agent: Account }> {
  service.clock.set(CLOCK_MILLISECONDS);
  const owner = await signUpCustomer(service, ANA_EMAIL);
  const agent = await signInAgent(service);
  return { owner, agent };
}

void test("a second housekeeping run an hour after the close leaves the closed ticket's updatedAt at the mark", async () => {
  const service = await startServiceHarness();
  try {
    const { owner, agent } = await setUp(service);
    const ticketId = await openResolvedTicket(service, owner, agent, CLOCK_MILLISECONDS);

    const markMilliseconds = CLOCK_MILLISECONDS + SEVEN_DAYS_MILLISECONDS;
    service.clock.set(markMilliseconds);
    runHousekeepingOnce(service);

    service.clock.set(markMilliseconds + HOUR_MILLISECONDS);
    runHousekeepingOnce(service);

    const ownerNow = await signInAgain(service, owner);
    const viewed = await viewTicket(service, ownerNow.token, ticketId);
    assert.equal((viewed.body as TicketBody).status, "closed");
    assert.equal((viewed.body as TicketBody).updatedAt, isoOf(markMilliseconds));
  } finally {
    await service.stop();
  }
});

void test("a housekeeping run past the mark closes only the resolved ticket, and leaves open and in_progress tickets as they were", async () => {
  const service = await startServiceHarness();
  try {
    const { owner, agent } = await setUp(service);
    const resolvedId = await openResolvedTicket(service, owner, agent, CLOCK_MILLISECONDS);
    const openId = (await openTicketOver(service, owner.token, { title: "Printer", description: "jammed" })).body as TicketBody;
    const progressId = (await openTicketOver(service, owner.token, { title: "Toner", description: "empty" })).body as TicketBody;
    service.clock.set(CLOCK_MILLISECONDS + SECOND_MILLISECONDS);
    assert.equal((await takeTicket(service, agent.token, progressId.id)).status, 200);

    service.clock.set(CLOCK_MILLISECONDS + SEVEN_DAYS_MILLISECONDS + DAY_MILLISECONDS);
    const ownerNow = await signInAgain(service, owner);
    const before = {
      open: (await viewTicket(service, ownerNow.token, openId.id)).body,
      progress: (await viewTicket(service, ownerNow.token, progressId.id)).body,
    };
    runHousekeepingOnce(service);

    assert.equal(((await viewTicket(service, ownerNow.token, resolvedId)).body as TicketBody).status, "closed");
    assert.deepEqual((await viewTicket(service, ownerNow.token, openId.id)).body, before.open);
    assert.deepEqual((await viewTicket(service, ownerNow.token, progressId.id)).body, before.progress);
  } finally {
    await service.stop();
  }
});

void test(`a housekeeping run closes all ${CLOSE_BATCH_SIZE + 1} expired tickets, more than one batch holds`, async () => {
  const service = await startServiceHarness();
  try {
    const { owner, agent } = await setUp(service);
    const ticketCount = CLOSE_BATCH_SIZE + 1;
    for (let index = 0; index < ticketCount; index += 1) {
      await openResolvedTicket(service, owner, agent, CLOCK_MILLISECONDS + index * RESOLVE_STEP_MILLISECONDS);
    }
    assert.equal(ticketStatusCount(service.database, "resolved"), ticketCount);

    service.clock.set(CLOCK_MILLISECONDS + ticketCount * RESOLVE_STEP_MILLISECONDS + SEVEN_DAYS_MILLISECONDS);
    runHousekeepingOnce(service);

    assert.equal(ticketStatusCount(service.database, "closed"), ticketCount);
    assert.equal(ticketStatusCount(service.database, "resolved"), 0);
  } finally {
    await service.stop();
  }
});

void test("a housekeeping run purges an expired session, keeps a live one, and refuses the expired token", async () => {
  const service = await startServiceHarness();
  try {
    service.clock.set(CLOCK_MILLISECONDS);
    const first = await signUpCustomer(service, ANA_EMAIL);

    service.clock.set(CLOCK_MILLISECONDS + SESSION_LIFETIME_MILLISECONDS + SECOND_MILLISECONDS);
    const second = await signInAgain(service, first);
    runHousekeepingOnce(service);

    assert.deepEqual(sessionTokenHashes(service.database), [sha256Hex(second.token)]);
    const expiredList = await listTickets(service, first.token);
    assert.equal(expiredList.status, 401);
    const liveList = await listTickets(service, second.token);
    assert.equal(liveList.status, 200);
  } finally {
    await service.stop();
  }
});

async function seedResolvedTicket(program: ProgramProcess, ownerToken: string, agentToken: string): Promise<string> {
  const ticketId = await openTicket(program, ownerToken);
  const taken = await program.send({ method: "POST", path: `${TICKETS_PATH}/${ticketId}/take`, authorization: bearer(agentToken) });
  assert.equal(taken.status, 200);
  const resolved = await program.send({ method: "POST", path: `${TICKETS_PATH}/${ticketId}/resolve`, authorization: bearer(agentToken) });
  assert.equal(resolved.status, 200);
  return ticketId;
}

async function statusOf(program: ProgramProcess, ownerToken: string, ticketId: string): Promise<string> {
  const viewed = await program.send({ method: "GET", path: `${TICKETS_PATH}/${ticketId}`, authorization: bearer(ownerToken) });
  return (viewed.body as { status: string }).status;
}

function backdateResolvedAt(directory: string, ticketId: string): void {
  const database = openDatabase(databasePathIn(directory));
  try {
    setResolvedAt(database, ticketId, Date.now() - SEVEN_DAYS_MILLISECONDS - DAY_MILLISECONDS);
  } finally {
    database.close();
  }
}

void test("[slow] housekeeping runs at start and again every 60 seconds", async () => {
  await withTemporaryDirectory(async (directory) => {
    const seed = await startProgramProcess({ databaseDirectory: directory });
    let ownerToken = "";
    let agentToken = "";
    let firstId = "";
    try {
      ownerToken = await signUpAndSignIn(seed, ANA_EMAIL, ANA_PASSWORD);
      agentToken = tokenOf(await postJson(seed, SIGN_IN_PATH, AGENT_CREDENTIALS));
      firstId = await seedResolvedTicket(seed, ownerToken, agentToken);
    } finally {
      await seed.stop();
    }
    backdateResolvedAt(directory, firstId);

    const program = await startProgramProcess({ databaseDirectory: directory });
    try {
      await waitUntil(async () => (await statusOf(program, ownerToken, firstId)) === "closed", STARTUP_DEADLINE_MILLISECONDS);

      const secondId = await seedResolvedTicket(program, ownerToken, agentToken);
      backdateResolvedAt(directory, secondId);
      await waitUntil(
        async () => (await statusOf(program, ownerToken, secondId)) === "closed",
        HOUSEKEEPING_INTERVAL_MILLISECONDS + HOUSEKEEPING_MARGIN_MILLISECONDS,
      );

      const runs = housekeepingLines(program.output()).filter((line) => line.msg === "housekeeping ran");
      assert.ok(runs.length >= 2, "the start run and the 60 second run both logged");
      assert.deepEqual(runs.slice(0, 2).map((line) => line.closed), [1, 1]);
    } finally {
      await program.stop();
    }
  });
});
