import assert from "node:assert/strict";
import { test } from "node:test";
import { sendRequest, startServiceHarness } from "./service.harness.js";

const CUSTOMER = { email: "customer@example.com", password: "customer-password-123" };

void test("a signed in customer lists an empty page of tickets", async () => {
  const service = await startServiceHarness();
  try {
    const signUp = await sendRequest(service.baseUrl, {
      method: "POST",
      path: "/auth/signup",
      contentType: "application/json",
      body: JSON.stringify(CUSTOMER),
    });
    assert.equal(signUp.status, 201);

    const signIn = await sendRequest(service.baseUrl, {
      method: "POST",
      path: "/auth/signin",
      contentType: "application/json",
      body: JSON.stringify(CUSTOMER),
    });
    assert.equal(signIn.status, 200);
    const { token } = signIn.body as { token: string };

    const list = await sendRequest(service.baseUrl, {
      method: "GET",
      path: "/tickets",
      authorization: `Bearer ${token}`,
    });
    assert.equal(list.status, 200);
    assert.deepEqual(list.body, { items: [], nextCursor: null });
  } finally {
    await service.stop();
  }
});
