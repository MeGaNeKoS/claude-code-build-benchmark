import assert from "node:assert/strict";
import { test } from "node:test";
import type { DatabaseConnection } from "../../src/infrastructure/database/database.js";
import { openDatabase } from "../../src/infrastructure/database/database.js";
import { AGENT_CREDENTIALS, startServiceHarness, type ServiceHarness } from "./service.harness.js";
import {
  hasFailureLine,
  housekeepingLines,
  runHousekeepingOnce,
  setResolvedAt,
} from "./housekeeping_steps.js";
import { databasePathIn, postJson, startProgramProcess, waitUntil, withTemporaryDirectory, type ProgramProcess } from "./program.process.js";
import { bearer, signUpAndSignIn, tokenOf } from "../accounts/account_steps.js";
import {
  openResolvedTicket,
  signInAgain,
  signInAgent,
  signUpCustomer,
  viewTicket,
  type Account,
} from "../tickets/ticket_steps.js";

const CLOCK_MILLISECONDS = Date.parse("2026-04-01T00:00:00.000Z");
const SECOND_MILLISECONDS = 1000;
const DAY_MILLISECONDS = 24 * 60 * 60 * 1000;
const SEVEN_DAYS_MILLISECONDS = 7 * DAY_MILLISECONDS;
const EIGHT_DAYS_MILLISECONDS = 8 * DAY_MILLISECONDS;
const HOUSEKEEPING_INTERVAL_MILLISECONDS = 60_000;
const HOUSEKEEPING_MARGIN_MILLISECONDS = 15_000;
const STARTUP_DEADLINE_MILLISECONDS = 20_000;
const ANA_EMAIL = "ana@example.com";
const ANA_PASSWORD = "ana-password-123";
const SIGN_IN_PATH = "/auth/signin";
const TICKETS_PATH = "/tickets";
const SESSIONS_TABLE = "sessions";
const PARKED_SESSIONS_TABLE = "sessions_parked";

type TicketBody = Record<string, unknown> & { id: string };

async function setUp(service: ServiceHarness): Promise<{ owner: Account; agent: Account }> {
  service.clock.set(CLOCK_MILLISECONDS);
  const owner = await signUpCustomer(service, ANA_EMAIL);
  const agent = await signInAgent(service);
  return { owner, agent };
}

void test("a housekeeping run one second before the 7 day mark closes nothing and leaves the resolved ticket as it was", async () => {
  const service = await startServiceHarness();
  try {
    const { owner, agent } = await setUp(service);
    const ticketId = await openResolvedTicket(service, owner, agent, CLOCK_MILLISECONDS);
    service.clock.set(CLOCK_MILLISECONDS + SEVEN_DAYS_MILLISECONDS - SECOND_MILLISECONDS);
    const ownerNow = await signInAgain(service, owner);
    const before = (await viewTicket(service, ownerNow.token, ticketId)).body;

    runHousekeepingOnce(service);

    assert.equal((before as TicketBody).status, "resolved");
    assert.deepEqual((await viewTicket(service, ownerNow.token, ticketId)).body, before);
  } finally {
    await service.stop();
  }
});

function withDatabase<Result>(directory: string, use: (database: DatabaseConnection) => Result): Result {
  const database = openDatabase(databasePathIn(directory));
  try {
    return use(database);
  } finally {
    database.close();
  }
}

async function seedResolvedTicket(program: ProgramProcess, ownerToken: string, agentToken: string): Promise<string> {
  const created = await postJson(program, "/tickets", { title: "Printer", description: "jammed" }, bearer(ownerToken));
  const ticketId = (created.body as TicketBody).id;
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

void test("[slow] a run whose session purge fails is logged, and the next run still closes what expired", async () => {
  await withTemporaryDirectory(async (directory) => {
    const seed = await startProgramProcess({ databaseDirectory: directory });
    let ownerToken = "";
    let agentToken = "";
    let expiredId = "";
    let laterId = "";
    try {
      ownerToken = await signUpAndSignIn(seed, ANA_EMAIL, ANA_PASSWORD);
      agentToken = tokenOf(await postJson(seed, SIGN_IN_PATH, AGENT_CREDENTIALS));
      expiredId = await seedResolvedTicket(seed, ownerToken, agentToken);
      laterId = await seedResolvedTicket(seed, ownerToken, agentToken);
    } finally {
      await seed.stop();
    }
    const program = await startProgramProcess({ databaseDirectory: directory });
    try {
      await waitUntil(
        () => housekeepingLines(program.output()).some((line) => line.msg === "housekeeping ran"),
        STARTUP_DEADLINE_MILLISECONDS,
      );
      withDatabase(directory, (database) => {
        setResolvedAt(database, expiredId, Date.now() - EIGHT_DAYS_MILLISECONDS);
        database.prepare(`ALTER TABLE ${SESSIONS_TABLE} RENAME TO ${PARKED_SESSIONS_TABLE}`).run();
      });
      await waitUntil(
        () => hasFailureLine(program.output()),
        HOUSEKEEPING_INTERVAL_MILLISECONDS + HOUSEKEEPING_MARGIN_MILLISECONDS,
      );
      withDatabase(directory, (database) => {
        setResolvedAt(database, laterId, Date.now() - EIGHT_DAYS_MILLISECONDS);
        database.prepare(`ALTER TABLE ${PARKED_SESSIONS_TABLE} RENAME TO ${SESSIONS_TABLE}`).run();
      });
      await waitUntil(
        async () => (await statusOf(program, ownerToken, laterId)) === "closed",
        HOUSEKEEPING_INTERVAL_MILLISECONDS + HOUSEKEEPING_MARGIN_MILLISECONDS,
      );

      assert.equal(await statusOf(program, ownerToken, expiredId), "closed");
      const lines = housekeepingLines(program.output());
      const failureIndex = lines.findIndex((line) => line.msg === "housekeeping run failed");
      assert.ok(failureIndex >= 0, "the failed run was logged");
      assert.ok(
        lines.slice(failureIndex + 1).some((line) => line.msg === "housekeeping ran" && line.closed === 1),
        "a later run completed and closed the ticket that expired after the failure",
      );
    } finally {
      await program.stop();
    }
  });
});
