import assert from "node:assert/strict";
import { test } from "node:test";
import {
  assertProblem,
  sendJson,
  startServiceHarness,
  type ExpectedProblem,
} from "../service/service.harness.js";

const REPETITIONS = 20;
const RACING_SIGN_UPS = 5;
const CREATED_STATUS = 201;
const SIGN_UP_PATH = "/auth/signup";
const PASSWORD = "racer-password-123";
const EMAIL_TAKEN: ExpectedProblem = {
  status: 409,
  code: "email_taken",
  title: "Email taken",
  detail: "that email already has an account",
};

function tally(labels: string[]): Record<string, number> {
  return labels.reduce<Record<string, number>>(
    (counts, label) => ({ ...counts, [label]: (counts[label] ?? 0) + 1 }),
    {},
  );
}

void test("five sign ups for one email together leave one 201, four email_taken, and one users row", async (context) => {
  const service = await startServiceHarness();
  try {
    const landings: string[] = [];
    for (let repetition = 0; repetition < REPETITIONS; repetition += 1) {
      const email = `racer.${repetition}@example.com`;
      const body = JSON.stringify({ email, password: PASSWORD });
      const responses = await Promise.all(
        Array.from({ length: RACING_SIGN_UPS }, () => sendJson(service.baseUrl, SIGN_UP_PATH, body)),
      );
      const createdCount = responses.filter((response) => response.status === CREATED_STATUS).length;
      assert.equal(createdCount, 1);
      const winnerIndex = responses.findIndex((response) => response.status === CREATED_STATUS);
      responses.forEach((response, index) => {
        if (index !== winnerIndex) {
          assertProblem(response, EMAIL_TAKEN);
        }
      });
      const rows = service.database.prepare("SELECT id, role FROM users WHERE email = ?").all(email);
      assert.deepEqual(rows, [{ id: (responses[winnerIndex].body as { id: string }).id, role: "customer" }]);
      landings.push(`sign up ${winnerIndex + 1} of ${RACING_SIGN_UPS} created the account`);
    }
    context.diagnostic(`landings over ${REPETITIONS} repetitions: ${JSON.stringify(tally(landings))}`);
  } finally {
    await service.stop();
  }
});
