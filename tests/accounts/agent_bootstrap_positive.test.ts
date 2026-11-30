import assert from "node:assert/strict";
import { test } from "node:test";
import { AGENT_CREDENTIALS, assertProblem } from "../service/service.harness.js";
import {
  postJson,
  startProgramProcess,
  withTemporaryDirectory,
  type ProgramVariables,
} from "../service/program.process.js";
import { bearer, openTicket, signUpAndSignIn, tokenOf, usersWithEmail } from "./account_steps.js";

const SIGN_IN_PATH = "/auth/signin";
const TAKE_PATH_SUFFIX = "/take";
const TICKETS_PATH = "/tickets";
const CUSTOMER_EMAIL = "ana@example.com";
const CUSTOMER_PASSWORD = "ana-password-123";
const ROTATED_AGENT_PASSWORD = "rotated-agent-password-456";
const INVALID_CREDENTIALS_PROBLEM = {
  status: 401,
  code: "invalid_credentials",
  title: "Invalid credentials",
  detail: "the email or password is wrong",
};

void test("an agent from config signs in and takes a customer's open ticket", async () => {
  await withTemporaryDirectory(async (directory) => {
    const program = await startProgramProcess({ databaseDirectory: directory });
    try {
      const agentSignIn = await postJson(program, SIGN_IN_PATH, AGENT_CREDENTIALS);
      assert.equal(agentSignIn.status, 200);
      const agentToken = tokenOf(agentSignIn);

      const customerToken = await signUpAndSignIn(program, CUSTOMER_EMAIL, CUSTOMER_PASSWORD);
      const ticketId = await openTicket(program, customerToken);
      const taken = await program.send({
        method: "POST",
        path: `${TICKETS_PATH}/${ticketId}${TAKE_PATH_SUFFIX}`,
        authorization: bearer(agentToken),
      });
      assert.equal(taken.status, 200);
    } finally {
      await program.stop();
    }

    assert.deepEqual(usersWithEmail(directory, AGENT_CREDENTIALS.email), [{ role: "agent" }]);
  });
});

void test("a restart over the same database keeps one agent row that signs in", async () => {
  await withTemporaryDirectory(async (directory) => {
    const first = await startProgramProcess({ databaseDirectory: directory });
    await first.stop();

    const second = await startProgramProcess({ databaseDirectory: directory });
    try {
      const signedIn = await postJson(second, SIGN_IN_PATH, AGENT_CREDENTIALS);
      assert.equal(signedIn.status, 200);
    } finally {
      await second.stop();
    }

    assert.deepEqual(usersWithEmail(directory, AGENT_CREDENTIALS.email), [{ role: "agent" }]);
  });
});

void test("a restart with a new AGENT_PASSWORD signs in with the new password and refuses the old one", async () => {
  await withTemporaryDirectory(async (directory) => {
    const first = await startProgramProcess({ databaseDirectory: directory });
    await first.stop();

    const rotation: ProgramVariables = { AGENT_PASSWORD: ROTATED_AGENT_PASSWORD };
    const second = await startProgramProcess({ databaseDirectory: directory, variables: rotation });
    try {
      const newSignIn = await postJson(second, SIGN_IN_PATH, {
        email: AGENT_CREDENTIALS.email,
        password: ROTATED_AGENT_PASSWORD,
      });
      assert.equal(newSignIn.status, 200);

      const oldSignIn = await postJson(second, SIGN_IN_PATH, AGENT_CREDENTIALS);
      assertProblem(oldSignIn, INVALID_CREDENTIALS_PROBLEM);
    } finally {
      await second.stop();
    }
  });
});
