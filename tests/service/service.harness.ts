import assert from "node:assert/strict";
import { mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { buildApp, type App } from "../../src/app.js";
import { loadConfig } from "../../src/infrastructure/config/config.js";
import {
  applyMigrations,
  openDatabase,
  type DatabaseConnection,
} from "../../src/infrastructure/database/database.js";
import type { Clock } from "../../src/pkg/clock/clock.js";
import type { ProblemBody } from "../../src/server/rest/problem.js";
import type { Housekeeping } from "../../src/server/jobs/housekeeping.js";

const MIGRATIONS_DIRECTORY = fileURLToPath(new URL("../../../migrations", import.meta.url));
const DATABASE_FILE_NAME = "tickets.db";
const TEMPORARY_DIRECTORY_PREFIX = "ticket-desk-test-";
const LOOPBACK_HOST = "127.0.0.1";
const FREE_PORT = 0;
const CLOCK_START_MILLISECONDS = Date.parse("2026-01-01T00:00:00.000Z");
const JSON_CONTENT_TYPE = "application/json";
const PROBLEM_CONTENT_TYPE = "application/problem+json";
const PROBLEM_TYPE_PREFIX = "urn:ticket-desk:problem:";
const PROBLEM_MEMBERS = ["code", "detail", "errors", "request_id", "status", "title", "type"];
const UUID_PATTERN = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/;

export const AGENT_CREDENTIALS = { email: "agent@example.com", password: "agent-password-123" };

export type Credentials = { email: string; password: string };

export type TestClock = Clock & {
  set(milliseconds: number): void;
  advance(milliseconds: number): void;
};

export type ServiceHarness = {
  baseUrl: string;
  clock: TestClock;
  agent: Credentials;
  database: DatabaseConnection;
  startHousekeeping: () => Housekeeping;
  stop: () => Promise<void>;
};

export type RequestOptions = {
  method: "GET" | "POST";
  path: string;
  authorization?: string;
  contentType?: string;
  body?: string;
};

export type HttpResponse = {
  status: number;
  headers: Headers;
  body: unknown;
};

export type ExpectedProblem = {
  status: number;
  code: string;
  title: string;
  detail: string;
  errors?: { field: string; code: string; detail: string }[];
};

export async function startServiceHarness(): Promise<ServiceHarness> {
  const directory = mkdtempSync(join(tmpdir(), TEMPORARY_DIRECTORY_PREFIX));
  const config = loadConfig({
    AGENT_EMAIL: AGENT_CREDENTIALS.email,
    AGENT_PASSWORD: AGENT_CREDENTIALS.password,
    DATABASE_PATH: join(directory, DATABASE_FILE_NAME),
    LOG_LEVEL: "silent",
  });
  const database = openDatabase(config.databasePath);
  const clock = createTestClock(CLOCK_START_MILLISECONDS);
  const housekeepingRuns: Housekeeping[] = [];
  let built: App | undefined;

  const stop = async (): Promise<void> => {
    try {
      housekeepingRuns.forEach((housekeeping) => housekeeping.stop());
      await built?.rest.app.close();
    } finally {
      database.close();
      rmSync(directory, { recursive: true, force: true });
    }
  };

  try {
    applyMigrations(database, MIGRATIONS_DIRECTORY);
    const app = buildApp({ config, db: database, clock });
    built = app;
    await app.bootstrapAgent();
    const baseUrl = await app.rest.app.listen({ host: LOOPBACK_HOST, port: FREE_PORT });
    return {
      baseUrl,
      clock,
      agent: AGENT_CREDENTIALS,
      database,
      startHousekeeping: () => {
        const housekeeping = app.startHousekeeping();
        housekeepingRuns.push(housekeeping);
        return housekeeping;
      },
      stop,
    };
  } catch (error) {
    await stop();
    throw error;
  }
}

function createTestClock(startMilliseconds: number): TestClock {
  let current = startMilliseconds;
  return {
    nowMilliseconds: () => current,
    set: (milliseconds) => {
      current = milliseconds;
    },
    advance: (milliseconds) => {
      current += milliseconds;
    },
  };
}

export async function sendRequest(baseUrl: string, options: RequestOptions): Promise<HttpResponse> {
  const headers: Record<string, string> = {};
  if (options.authorization !== undefined) {
    headers.Authorization = options.authorization;
  }
  if (options.contentType !== undefined) {
    headers["Content-Type"] = options.contentType;
  }
  const response = await fetch(`${baseUrl}${options.path}`, {
    method: options.method,
    headers,
    body: options.body,
  });
  const text = await response.text();
  return {
    status: response.status,
    headers: response.headers,
    body: text === "" ? undefined : JSON.parse(text),
  };
}

export function sendJson(baseUrl: string, path: string, bodyText: string): Promise<HttpResponse> {
  return sendRequest(baseUrl, { method: "POST", path, contentType: JSON_CONTENT_TYPE, body: bodyText });
}

export function assertProblem(response: HttpResponse, expected: ExpectedProblem): void {
  assert.equal(response.status, expected.status);
  assert.equal(response.headers.get("content-type"), PROBLEM_CONTENT_TYPE);
  if (expected.status === 401) {
    assert.equal(response.headers.get("www-authenticate"), "Bearer");
  }
  const body = response.body as ProblemBody;
  assert.deepEqual(Object.keys(body).sort(), PROBLEM_MEMBERS);
  assert.equal(body.type, `${PROBLEM_TYPE_PREFIX}${expected.code.replaceAll("_", "-")}`);
  assert.equal(body.title, expected.title);
  assert.equal(body.status, expected.status);
  assert.equal(body.detail, expected.detail);
  assert.equal(body.code, expected.code);
  assert.match(body.request_id, UUID_PATTERN);
  assert.deepEqual(body.errors, expected.errors ?? []);
}
