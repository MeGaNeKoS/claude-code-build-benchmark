import assert from "node:assert/strict";
import { test } from "node:test";
import {
  assertProblem,
  sendJson,
  startServiceHarness,
  type ExpectedProblem,
  type ServiceHarness,
} from "../service/service.harness.js";
import { postJson, startProgramProcess } from "../service/program.process.js";

const SIGN_UP_PATH = "/auth/signup";
const PASSWORD = "ana-password-123";
const DISTINCTIVE_PASSWORD = "distinctive-pass-9731";
const OVERLOAD_REQUEST_COUNT = 120;
const OVERLOADED_RETRY_AFTER = "1";
const BODY_NOT_OBJECT_ERROR = {
  field: "body",
  code: "not_object",
  detail: "the request body must be a JSON object",
};
const MISSING_EMAIL_ERROR = { field: "email", code: "required", detail: "email is required" };
const MISSING_PASSWORD_ERROR = { field: "password", code: "required", detail: "password is required" };

function emailOfLength(length: number): string {
  const localPart = "a".repeat(64);
  const domainWithoutSuffix = "b".repeat(length - localPart.length - "@".length - ".com".length);
  return `${localPart}@${domainWithoutSuffix}.com`;
}

function invalidFieldsProblem(errors: ExpectedProblem["errors"]): ExpectedProblem {
  return {
    status: 400,
    code: "request_invalid",
    title: "Request invalid",
    detail: "the request has invalid fields",
    errors,
  };
}

function countUsersWithEmail(service: ServiceHarness, email: string): number {
  const row = service.database.prepare("SELECT COUNT(*) AS count FROM users WHERE email = ?").get(email) as {
    count: number;
  };
  return row.count;
}

const EMAIL_TAKEN_PROBLEM: ExpectedProblem = {
  status: 409,
  code: "email_taken",
  title: "Email taken",
  detail: "that email already has an account",
  errors: [],
};

const EMAIL_TAKEN_ROWS = [
  { name: "the same email again answers email_taken", email: "ana@example.com" },
  { name: "the email in upper case answers email_taken", email: "ANA@EXAMPLE.COM" },
  { name: "the email with surrounding spaces answers email_taken", email: " ana@example.com " },
];

for (const row of EMAIL_TAKEN_ROWS) {
  void test(row.name, async () => {
    const service = await startServiceHarness();
    try {
      const first = await sendJson(
        service.baseUrl,
        SIGN_UP_PATH,
        JSON.stringify({ email: "ana@example.com", password: PASSWORD }),
      );
      assert.equal(first.status, 201);

      const second = await sendJson(
        service.baseUrl,
        SIGN_UP_PATH,
        JSON.stringify({ email: row.email, password: PASSWORD }),
      );
      assertProblem(second, EMAIL_TAKEN_PROBLEM);
      assert.equal(countUsersWithEmail(service, "ana@example.com"), 1);
    } finally {
      await service.stop();
    }
  });
}

type FieldRuleRow = {
  name: string;
  body: string;
  errors: NonNullable<ExpectedProblem["errors"]>;
};

const FIELD_RULE_ROWS: FieldRuleRow[] = [
  {
    name: "a missing email answers request_invalid naming the email",
    body: JSON.stringify({ password: PASSWORD }),
    errors: [MISSING_EMAIL_ERROR],
  },
  {
    name: "a missing password answers request_invalid naming the password",
    body: JSON.stringify({ email: "ana@example.com" }),
    errors: [MISSING_PASSWORD_ERROR],
  },
  {
    name: "a missing email and password answers two field errors",
    body: JSON.stringify({}),
    errors: [MISSING_EMAIL_ERROR, MISSING_PASSWORD_ERROR],
  },
  {
    name: "an email without @ answers invalid_address",
    body: JSON.stringify({ email: "ana.example.com", password: PASSWORD }),
    errors: [{ field: "email", code: "invalid_address", detail: "the email is not a valid address" }],
  },
  {
    name: "an email whose domain has no dot answers invalid_address",
    body: JSON.stringify({ email: "ana@example", password: PASSWORD }),
    errors: [{ field: "email", code: "invalid_address", detail: "the email is not a valid address" }],
  },
  {
    name: "an email with a space inside answers invalid_address",
    body: JSON.stringify({ email: "a b@example.com", password: PASSWORD }),
    errors: [{ field: "email", code: "invalid_address", detail: "the email is not a valid address" }],
  },
  {
    name: "an email of 255 characters answers too_long",
    body: JSON.stringify({ email: emailOfLength(255), password: PASSWORD }),
    errors: [{ field: "email", code: "too_long", detail: "the email is longer than 254 characters" }],
  },
  {
    name: "a password of 11 characters answers too_short",
    body: JSON.stringify({ email: "ana@example.com", password: "p".repeat(11) }),
    errors: [{ field: "password", code: "too_short", detail: "the password is shorter than 12 characters" }],
  },
  {
    name: "a password of 129 characters answers too_long",
    body: JSON.stringify({ email: "ana@example.com", password: "p".repeat(129) }),
    errors: [{ field: "password", code: "too_long", detail: "the password is longer than 128 characters" }],
  },
  {
    name: "an email that is not a string answers not_string",
    body: JSON.stringify({ email: 5, password: PASSWORD }),
    errors: [{ field: "email", code: "not_string", detail: "email must be a string" }],
  },
  {
    name: "a bad email and a short password answer two field errors",
    body: JSON.stringify({ email: "bad", password: "short" }),
    errors: [
      { field: "email", code: "invalid_address", detail: "the email is not a valid address" },
      { field: "password", code: "too_short", detail: "the password is shorter than 12 characters" },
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
      const response = await sendJson(service.baseUrl, SIGN_UP_PATH, row.body);
      assertProblem(response, invalidFieldsProblem(row.errors));
    } finally {
      await service.stop();
    }
  });
}

void test("a sign up with a distinctive password writes no log line containing the password", async () => {
  const program = await startProgramProcess();
  let log = "";
  try {
    const response = await postJson(program, SIGN_UP_PATH, { email: "ana@example.com", password: DISTINCTIVE_PASSWORD });
    assert.equal(response.status, 201);
  } finally {
    log = await program.stop();
  }

  assert.ok(log.includes("/auth/signup"), "the log holds the sign up request line");
  assert.equal(log.includes(DISTINCTIVE_PASSWORD), false);
});

void test("[slow] an overloaded sign up answers 503 and writes no user row", async () => {
  const service = await startServiceHarness();
  try {
    const emails = Array.from({ length: OVERLOAD_REQUEST_COUNT }, (_, index) => `load${index}@example.com`);
    const responses = await Promise.all(
      emails.map((email) => sendJson(service.baseUrl, SIGN_UP_PATH, JSON.stringify({ email, password: PASSWORD }))),
    );

    const overloaded = responses.filter((response) => response.status === 503);
    assert.ok(overloaded.length > 0, "at least one sign up was refused as overloaded");
    for (const response of overloaded) {
      assertProblem(response, {
        status: 503,
        code: "overloaded",
        title: "Overloaded",
        detail: "the service is busy, retry shortly",
      });
      assert.equal(response.headers.get("retry-after"), OVERLOADED_RETRY_AFTER);
    }

    responses.forEach((response, index) => {
      const expectedRows = response.status === 201 ? 1 : 0;
      assert.ok(response.status === 201 || response.status === 503, `unexpected status ${response.status}`);
      assert.equal(countUsersWithEmail(service, emails[index]), expectedRows);
    });
  } finally {
    await service.stop();
  }
});
