import assert from "node:assert/strict";
import { test } from "node:test";
import {
  assertProblem,
  sendJson,
  sendRequest,
  startServiceHarness,
  type ExpectedProblem,
  type ServiceHarness,
} from "../service/service.harness.js";
import { startProgramProcess, type ProgramProcess } from "../service/program.process.js";

const SIGN_UP_PATH = "/auth/signup";
const SIGN_IN_PATH = "/auth/signin";
const TICKETS_PATH = "/tickets";
const PASSWORD = "ana-password-123";
const WRONG_PASSWORD = "wrong-password-999";
const CLOCK_MILLISECONDS = Date.parse("2026-03-01T00:00:00.000Z");
const SESSION_LIFETIME_MILLISECONDS = 24 * 60 * 60 * 1000;
const FAILURE_WINDOW_MILLISECONDS = 15 * 60 * 1000;
const SECOND_MILLISECONDS = 1000;
const MAX_FAILURES_PER_WINDOW = 5;
const DISTINCTIVE_PASSWORD = "distinctive-pass-4481";
const FULL_WINDOW_RETRY_AFTER = String(FAILURE_WINDOW_MILLISECONDS / SECOND_MILLISECONDS);
const LAST_SECOND_RETRY_AFTER = "1";
const REJECTED_TOKEN_DETAIL = "the bearer token is unknown or has expired";
const BODY_NOT_OBJECT_ERROR = {
  field: "body",
  code: "not_object",
  detail: "the request body must be a JSON object",
};

const INVALID_CREDENTIALS_PROBLEM: ExpectedProblem = {
  status: 401,
  code: "invalid_credentials",
  title: "Invalid credentials",
  detail: "the email or password is wrong",
  errors: [],
};

const TOO_MANY_ATTEMPTS_PROBLEM: ExpectedProblem = {
  status: 429,
  code: "too_many_attempts",
  title: "Too many attempts",
  detail: "too many failed sign ins for this email, try again later",
  errors: [],
};

function invalidFieldsProblem(errors: NonNullable<ExpectedProblem["errors"]>): ExpectedProblem {
  return {
    status: 400,
    code: "request_invalid",
    title: "Request invalid",
    detail: "the request has invalid fields",
    errors,
  };
}

function emailOfLength(length: number): string {
  const localPart = "a".repeat(64);
  const domainWithoutSuffix = "b".repeat(length - localPart.length - "@".length - ".com".length);
  return `${localPart}@${domainWithoutSuffix}.com`;
}

function signInBody(email: string, password: string): string {
  return JSON.stringify({ email, password });
}

function signIn(service: ServiceHarness, email: string, password: string) {
  return sendJson(service.baseUrl, SIGN_IN_PATH, signInBody(email, password));
}

async function signUp(service: ServiceHarness, email: string, password: string): Promise<void> {
  const created = await sendJson(service.baseUrl, SIGN_UP_PATH, signInBody(email, password));
  assert.equal(created.status, 201);
}

function withoutRequestId(body: unknown): Record<string, unknown> {
  const copy = { ...(body as Record<string, unknown>) };
  delete copy.request_id;
  return copy;
}

void test("a wrong password and an unknown email answer the same invalid_credentials body", async () => {
  const service = await startServiceHarness();
  try {
    await signUp(service, "ana@example.com", PASSWORD);

    const wrongPassword = await signIn(service, "ana@example.com", WRONG_PASSWORD);
    const unknownEmail = await signIn(service, "nobody@example.com", PASSWORD);

    assertProblem(wrongPassword, INVALID_CREDENTIALS_PROBLEM);
    assertProblem(unknownEmail, INVALID_CREDENTIALS_PROBLEM);
    assert.deepEqual(withoutRequestId(unknownEmail.body), withoutRequestId(wrongPassword.body));
  } finally {
    await service.stop();
  }
});

void test("a token is refused at its expiry with authorization_invalid", async () => {
  const service = await startServiceHarness();
  try {
    service.clock.set(CLOCK_MILLISECONDS);
    await signUp(service, "ana@example.com", PASSWORD);
    const signedIn = await signIn(service, "ana@example.com", PASSWORD);
    const { token } = signedIn.body as { token: string };

    service.clock.set(CLOCK_MILLISECONDS + SESSION_LIFETIME_MILLISECONDS);
    const list = await sendRequest(service.baseUrl, {
      method: "GET",
      path: TICKETS_PATH,
      authorization: `Bearer ${token}`,
    });
    assertProblem(list, {
      status: 401,
      code: "authorization_invalid",
      title: "Authorization invalid",
      detail: REJECTED_TOKEN_DETAIL,
      errors: [],
    });
  } finally {
    await service.stop();
  }
});

type FieldRuleRow = {
  name: string;
  body: string;
  errors: NonNullable<ExpectedProblem["errors"]>;
};

const FIELD_RULE_ROWS: FieldRuleRow[] = [
  {
    name: "a missing email answers request_invalid naming the email",
    body: JSON.stringify({ password: PASSWORD }),
    errors: [{ field: "email", code: "required", detail: "email is required" }],
  },
  {
    name: "a missing password answers request_invalid naming the password",
    body: JSON.stringify({ email: "ana@example.com" }),
    errors: [{ field: "password", code: "required", detail: "password is required" }],
  },
  {
    name: "a missing email and password answer two field errors",
    body: JSON.stringify({}),
    errors: [
      { field: "email", code: "required", detail: "email is required" },
      { field: "password", code: "required", detail: "password is required" },
    ],
  },
  {
    name: "an email that is not a string answers not_string",
    body: JSON.stringify({ email: 5, password: PASSWORD }),
    errors: [{ field: "email", code: "not_string", detail: "email must be a string" }],
  },
  {
    name: "a password that is not a string answers not_string",
    body: JSON.stringify({ email: "ana@example.com", password: 5 }),
    errors: [{ field: "password", code: "not_string", detail: "password must be a string" }],
  },
  {
    name: "an email without @ answers invalid_address",
    body: JSON.stringify({ email: "ana.example.com", password: PASSWORD }),
    errors: [{ field: "email", code: "invalid_address", detail: "the email is not a valid address" }],
  },
  {
    name: "an email of 255 characters answers too_long",
    body: JSON.stringify({ email: emailOfLength(255), password: PASSWORD }),
    errors: [{ field: "email", code: "too_long", detail: "the email is longer than 254 characters" }],
  },
  {
    name: "an empty password answers empty",
    body: JSON.stringify({ email: "ana@example.com", password: "" }),
    errors: [{ field: "password", code: "empty", detail: "the password is empty" }],
  },
  {
    name: "a password of 129 characters answers too_long",
    body: JSON.stringify({ email: "ana@example.com", password: "p".repeat(129) }),
    errors: [{ field: "password", code: "too_long", detail: "the password is longer than 128 characters" }],
  },
  {
    name: "a bad email and an empty password answer two field errors",
    body: JSON.stringify({ email: "bad", password: "" }),
    errors: [
      { field: "email", code: "invalid_address", detail: "the email is not a valid address" },
      { field: "password", code: "empty", detail: "the password is empty" },
    ],
  },
  {
    name: "a JSON array body answers request_invalid naming the body",
    body: "[]",
    errors: [BODY_NOT_OBJECT_ERROR],
  },
  {
    name: "a JSON string body answers request_invalid naming the body",
    body: JSON.stringify("text"),
    errors: [BODY_NOT_OBJECT_ERROR],
  },
];

for (const row of FIELD_RULE_ROWS) {
  void test(row.name, async () => {
    const service = await startServiceHarness();
    try {
      const response = await sendJson(service.baseUrl, SIGN_IN_PATH, row.body);
      assertProblem(response, invalidFieldsProblem(row.errors));
    } finally {
      await service.stop();
    }
  });
}

void test("five wrong passwords lock the email until its 15 minute window ends", async () => {
  const service = await startServiceHarness();
  try {
    service.clock.set(CLOCK_MILLISECONDS);
    await signUp(service, "ana@example.com", PASSWORD);
    await signUp(service, "bo@example.com", PASSWORD);

    for (let attempt = 0; attempt < MAX_FAILURES_PER_WINDOW; attempt += 1) {
      assertProblem(await signIn(service, "ana@example.com", WRONG_PASSWORD), INVALID_CREDENTIALS_PROBLEM);
    }

    const locked = await signIn(service, "ana@example.com", PASSWORD);
    assertProblem(locked, TOO_MANY_ATTEMPTS_PROBLEM);
    assert.equal(locked.headers.get("retry-after"), FULL_WINDOW_RETRY_AFTER);

    const otherEmail = await signIn(service, "bo@example.com", PASSWORD);
    assert.equal(otherEmail.status, 200);

    service.clock.set(CLOCK_MILLISECONDS + FAILURE_WINDOW_MILLISECONDS - SECOND_MILLISECONDS);
    const oneSecondBeforeEnd = await signIn(service, "ana@example.com", PASSWORD);
    assertProblem(oneSecondBeforeEnd, TOO_MANY_ATTEMPTS_PROBLEM);
    assert.equal(oneSecondBeforeEnd.headers.get("retry-after"), LAST_SECOND_RETRY_AFTER);

    service.clock.set(CLOCK_MILLISECONDS + FAILURE_WINDOW_MILLISECONDS);
    const atEnd = await signIn(service, "ana@example.com", PASSWORD);
    assert.equal(atEnd.status, 200);
  } finally {
    await service.stop();
  }
});

async function signUpSignInAndList(program: ProgramProcess): Promise<string> {
  const created = await program.send({
    method: "POST",
    path: SIGN_UP_PATH,
    contentType: "application/json",
    body: signInBody("ana@example.com", DISTINCTIVE_PASSWORD),
  });
  assert.equal(created.status, 201);

  const signedIn = await program.send({
    method: "POST",
    path: SIGN_IN_PATH,
    contentType: "application/json",
    body: signInBody("ana@example.com", DISTINCTIVE_PASSWORD),
  });
  assert.equal(signedIn.status, 200);
  const { token } = signedIn.body as { token: string };

  const list = await program.send({ method: "GET", path: TICKETS_PATH, authorization: `Bearer ${token}` });
  assert.equal(list.status, 200);
  return token;
}

void test("a sign in, a sign up, and a ticket list write no log line containing the password or the token", async () => {
  const program = await startProgramProcess();
  let token = "";
  let log: string;
  try {
    token = await signUpSignInAndList(program);
  } finally {
    log = await program.stop();
  }
  assert.ok(log.includes(SIGN_IN_PATH), "the log holds the sign in request line");
  assert.equal(log.includes(DISTINCTIVE_PASSWORD), false);
  assert.equal(log.includes(token), false);
});
