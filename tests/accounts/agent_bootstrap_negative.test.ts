import assert from "node:assert/strict";
import { test } from "node:test";
import { assertProblem } from "../service/service.harness.js";
import {
  isListening,
  postJson,
  spawnProgram,
  startProgramProcess,
  withTemporaryDirectory,
  type ProgramVariables,
} from "../service/program.process.js";
import { bearer, openTicket, signUpAndSignIn, usersWithEmail } from "./account_steps.js";

const SIGN_UP_PATH = "/auth/signup";
const TAKE_PATH_SUFFIX = "/take";
const TICKETS_PATH = "/tickets";
const CUSTOMER_EMAIL = "ana@example.com";
const CUSTOMER_PASSWORD = "ana-password-123";
const NEW_CUSTOMER_EMAIL = "new@example.com";
const CUSTOMER_EMAIL_REFUSAL = "AGENT_EMAIL belongs to a customer account";
const AGENTS_ONLY_TAKE_PROBLEM = {
  status: 403,
  code: "agents_only",
  title: "Agents only",
  detail: "only agents take tickets",
  errors: [],
};

type AgentFieldRow = {
  name: string;
  variables: ProgramVariables;
  variable: string;
};

const AGENT_FIELD_ROWS: AgentFieldRow[] = [
  {
    name: "an AGENT_PASSWORD of 11 characters refuses the start and names AGENT_PASSWORD",
    variables: { AGENT_PASSWORD: "p".repeat(11) },
    variable: "AGENT_PASSWORD",
  },
  {
    name: "an AGENT_EMAIL without an @ refuses the start and names AGENT_EMAIL",
    variables: { AGENT_EMAIL: "agent.example.com" },
    variable: "AGENT_EMAIL",
  },
  {
    name: "a missing AGENT_EMAIL refuses the start and names AGENT_EMAIL",
    variables: { AGENT_EMAIL: undefined },
    variable: "AGENT_EMAIL",
  },
  {
    name: "a missing AGENT_PASSWORD refuses the start and names AGENT_PASSWORD",
    variables: { AGENT_PASSWORD: undefined },
    variable: "AGENT_PASSWORD",
  },
];

void test("a sign up never makes an agent, so its take answers agents_only", async () => {
  const program = await startProgramProcess();
  try {
    const created = await postJson(program, SIGN_UP_PATH, { email: NEW_CUSTOMER_EMAIL, password: CUSTOMER_PASSWORD });
    assert.equal(created.status, 201);
    assert.equal((created.body as { role: string }).role, "customer");

    const customerToken = await signUpAndSignIn(program, CUSTOMER_EMAIL, CUSTOMER_PASSWORD);
    const ticketId = await openTicket(program, customerToken);
    const taken = await program.send({
      method: "POST",
      path: `${TICKETS_PATH}/${ticketId}${TAKE_PATH_SUFFIX}`,
      authorization: bearer(customerToken),
    });
    assertProblem(taken, AGENTS_ONLY_TAKE_PROBLEM);
  } finally {
    await program.stop();
  }
});

void test("an AGENT_EMAIL that belongs to a customer refuses the start and leaves the customer row unchanged", async () => {
  await withTemporaryDirectory(async (directory) => {
    const customerStart = await startProgramProcess({ databaseDirectory: directory });
    try {
      const created = await postJson(customerStart, SIGN_UP_PATH, {
        email: CUSTOMER_EMAIL,
        password: CUSTOMER_PASSWORD,
      });
      assert.equal(created.status, 201);
    } finally {
      await customerStart.stop();
    }

    const refused = await spawnProgram({
      databaseDirectory: directory,
      variables: { AGENT_EMAIL: CUSTOMER_EMAIL },
    });
    try {
      const status = await refused.waitForExit();
      assert.notEqual(status.code, 0);
      assert.ok(refused.errorOutput().includes(CUSTOMER_EMAIL_REFUSAL));
      assert.equal(await isListening(refused.baseUrl), false);
    } finally {
      await refused.kill();
    }

    assert.deepEqual(usersWithEmail(directory, CUSTOMER_EMAIL), [{ role: "customer" }]);
  });
});

for (const row of AGENT_FIELD_ROWS) {
  void test(row.name, async () => {
    await withTemporaryDirectory(async (directory) => {
      const refused = await spawnProgram({ databaseDirectory: directory, variables: row.variables });
      try {
        const status = await refused.waitForExit();
        assert.notEqual(status.code, 0);
        assert.ok(refused.errorOutput().includes(row.variable));
        assert.equal(await isListening(refused.baseUrl), false);
      } finally {
        await refused.kill();
      }
    });
  });
}
