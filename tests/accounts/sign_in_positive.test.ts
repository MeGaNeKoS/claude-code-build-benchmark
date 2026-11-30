import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { test } from "node:test";
import { sendJson, sendRequest, startServiceHarness, type ServiceHarness } from "../service/service.harness.js";

const SIGN_UP_PATH = "/auth/signup";
const SIGN_IN_PATH = "/auth/signin";
const TICKETS_PATH = "/tickets";
const PASSWORD = "ana-password-123";
const CLOCK_MILLISECONDS = Date.parse("2026-03-01T00:00:00.000Z");
const SESSION_LIFETIME_MILLISECONDS = 24 * 60 * 60 * 1000;
const SECOND_MILLISECONDS = 1000;
const TOKEN_PATTERN = /^[A-Za-z0-9_-]{43}$/;
const SESSION_COLUMNS = ["created_at", "expires_at", "token_hash", "user_id"];

async function signUpAna(service: ServiceHarness): Promise<void> {
  const created = await sendJson(
    service.baseUrl,
    SIGN_UP_PATH,
    JSON.stringify({ email: "ana@example.com", password: PASSWORD }),
  );
  assert.equal(created.status, 201);
}

async function signIn(service: ServiceHarness, email: string): Promise<{ token: string; expiresAt: string }> {
  const signedIn = await sendJson(service.baseUrl, SIGN_IN_PATH, JSON.stringify({ email, password: PASSWORD }));
  assert.equal(signedIn.status, 200);
  return signedIn.body as { token: string; expiresAt: string };
}

function listTickets(service: ServiceHarness, token: string) {
  return sendRequest(service.baseUrl, { method: "GET", path: TICKETS_PATH, authorization: `Bearer ${token}` });
}

void test("a sign in with the email in another letter case answers a token that lists tickets", async () => {
  const service = await startServiceHarness();
  try {
    service.clock.set(CLOCK_MILLISECONDS);
    await signUpAna(service);

    const signedIn = await sendJson(
      service.baseUrl,
      SIGN_IN_PATH,
      JSON.stringify({ email: "ANA@Example.com", password: PASSWORD }),
    );
    assert.equal(signedIn.status, 200);
    assert.deepEqual(Object.keys(signedIn.body as object).sort(), ["expiresAt", "token"]);
    const { token, expiresAt } = signedIn.body as { token: string; expiresAt: string };
    assert.match(token, TOKEN_PATTERN);
    assert.equal(expiresAt, new Date(CLOCK_MILLISECONDS + SESSION_LIFETIME_MILLISECONDS).toISOString());

    const list = await listTickets(service, token);
    assert.equal(list.status, 200);
    assert.deepEqual(list.body, { items: [], nextCursor: null });
  } finally {
    await service.stop();
  }
});

void test("a stored session holds the SHA-256 of the token and never the token", async () => {
  const service = await startServiceHarness();
  try {
    await signUpAna(service);
    const { token } = await signIn(service, "ana@example.com");

    const rows = service.database.prepare("SELECT * FROM sessions").all() as Record<string, unknown>[];
    assert.equal(rows.length, 1);
    const [row] = rows;
    assert.deepEqual(Object.keys(row).sort(), SESSION_COLUMNS);
    assert.equal(row.token_hash, createHash("sha256").update(token).digest("hex"));
    assert.equal(Object.values(row).includes(token), false);
  } finally {
    await service.stop();
  }
});

void test("a token is still accepted one second before its expiry", async () => {
  const service = await startServiceHarness();
  try {
    service.clock.set(CLOCK_MILLISECONDS);
    await signUpAna(service);
    const { token } = await signIn(service, "ana@example.com");

    service.clock.set(CLOCK_MILLISECONDS + SESSION_LIFETIME_MILLISECONDS - SECOND_MILLISECONDS);
    const list = await listTickets(service, token);
    assert.equal(list.status, 200);
  } finally {
    await service.stop();
  }
});
