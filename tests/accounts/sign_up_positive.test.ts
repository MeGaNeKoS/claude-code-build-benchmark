import assert from "node:assert/strict";
import { test } from "node:test";
import { sendJson, startServiceHarness, type ServiceHarness } from "../service/service.harness.js";

const SIGN_UP_PATH = "/auth/signup";
const SIGN_IN_PATH = "/auth/signin";
const PASSWORD = "ana-password-123";
const UUID_PATTERN = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/;
const STORED_HASH_PATTERN = /^scrypt\$N=32768,r=8,p=1,dkLen=64\$[A-Za-z0-9+/]+=*\$[A-Za-z0-9+/]+=*$/;
const SIGN_UP_MEMBERS = ["createdAt", "email", "id", "role"];
const CLOCK_MILLISECONDS = Date.parse("2026-02-03T04:05:06.000Z");

function emailOfLength(length: number): string {
  const localPart = "a".repeat(64);
  const domainWithoutSuffix = "b".repeat(length - localPart.length - "@".length - ".com".length);
  return `${localPart}@${domainWithoutSuffix}.com`;
}

type BoundaryRow = {
  name: string;
  email: string;
  password: string;
};

const ACCEPTED_BOUNDARY_ROWS: BoundaryRow[] = [
  { name: "a password of exactly 12 characters is accepted", email: "min.password@example.com", password: "p".repeat(12) },
  { name: "a password of exactly 128 characters is accepted", email: "max.password@example.com", password: "p".repeat(128) },
  { name: "an email of exactly 254 characters is accepted", email: emailOfLength(254), password: PASSWORD },
];

async function signUp(service: ServiceHarness, email: string, password: string) {
  return sendJson(service.baseUrl, SIGN_UP_PATH, JSON.stringify({ email, password }));
}

void test("a sign up normalizes the email, answers 201 with the user, and the same credentials sign in", async () => {
  const service = await startServiceHarness();
  try {
    service.clock.set(CLOCK_MILLISECONDS);
    const body = JSON.stringify({ email: " Ana@Example.com ", password: PASSWORD });

    const created = await sendJson(service.baseUrl, SIGN_UP_PATH, body);
    assert.equal(created.status, 201);
    const user = created.body as Record<string, unknown>;
    assert.deepEqual(Object.keys(user).sort(), SIGN_UP_MEMBERS);
    assert.match(user.id as string, UUID_PATTERN);
    assert.equal(user.email, "ana@example.com");
    assert.equal(user.role, "customer");
    assert.equal(user.createdAt, new Date(CLOCK_MILLISECONDS).toISOString());

    const signedIn = await sendJson(service.baseUrl, SIGN_IN_PATH, body);
    assert.equal(signedIn.status, 200);
    assert.equal(typeof (signedIn.body as { token: unknown }).token, "string");
  } finally {
    await service.stop();
  }
});

void test("a stored password is a scrypt hash that does not contain the password", async () => {
  const service = await startServiceHarness();
  try {
    const created = await signUp(service, "ana@example.com", PASSWORD);
    assert.equal(created.status, 201);

    const row = service.database
      .prepare("SELECT password_hash FROM users WHERE email = ?")
      .get("ana@example.com") as { password_hash: string };
    assert.match(row.password_hash, STORED_HASH_PATTERN);
    assert.equal(row.password_hash.includes(PASSWORD), false);
  } finally {
    await service.stop();
  }
});

for (const row of ACCEPTED_BOUNDARY_ROWS) {
  void test(row.name, async () => {
    const service = await startServiceHarness();
    try {
      const created = await signUp(service, row.email, row.password);
      assert.equal(created.status, 201);
      assert.equal((created.body as { email: string }).email, row.email);
    } finally {
      await service.stop();
    }
  });
}
