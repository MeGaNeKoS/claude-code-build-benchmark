import assert from "node:assert/strict";
import { buildApp } from "../../src/app.js";
import { loadConfig } from "../../src/infrastructure/config/config.js";
import { sendJson, sendRequest, type HttpResponse, type ServiceHarness } from "../service/service.harness.js";

const SIGN_UP_PATH = "/auth/signup";
const SETUP_STEP_MILLISECONDS = 1000;
const SIGN_IN_PATH = "/auth/signin";
const TICKETS_PATH = "/tickets";
const PASSWORD = "ana-password-123";

export type Account = { id: string; token: string; email: string; password: string };

export function bearer(token: string): string {
  return `Bearer ${token}`;
}

export function ticketPath(ticketId: string): string {
  return `${TICKETS_PATH}/${ticketId}`;
}

export function jsonBody(value: unknown): string {
  return JSON.stringify(value);
}

export function queryOf(parameters: Record<string, string>): string {
  const text = new URLSearchParams(parameters).toString();
  return text === "" ? "" : `?${text}`;
}

export function summaryOf(ticket: Record<string, unknown>): Record<string, unknown> {
  const summary = { ...ticket };
  delete summary.comments;
  return summary;
}

export async function signUpCustomer(service: ServiceHarness, email: string): Promise<Account> {
  const created = await sendJson(service.baseUrl, SIGN_UP_PATH, jsonBody({ email, password: PASSWORD }));
  assert.equal(created.status, 201);
  const id = (created.body as { id: string }).id;
  const token = await signInToken(service, email, PASSWORD);
  return { id, token, email, password: PASSWORD };
}

export async function signInAgent(service: ServiceHarness): Promise<Account> {
  const { email, password } = service.agent;
  const token = await signInToken(service, email, password);
  const row = service.database.prepare("SELECT id FROM users WHERE email = ?").get(service.agent.email) as {
    id: string;
  };
  return { id: row.id, token, email: service.agent.email, password: service.agent.password };
}

export async function signInAgain(service: ServiceHarness, account: Account): Promise<Account> {
  return { ...account, token: await signInToken(service, account.email, account.password) };
}

export async function openResolvedTicket(
  service: ServiceHarness,
  owner: Account,
  agent: Account,
  resolvedAtMilliseconds: number,
): Promise<string> {
  const openedAtMilliseconds = resolvedAtMilliseconds - 2 * SETUP_STEP_MILLISECONDS;
  service.clock.set(openedAtMilliseconds);
  const opened = await openTicket(service, owner.token, { title: "Printer", description: "jammed" });
  assert.equal(opened.status, 201);
  const ticketId = (opened.body as { id: string }).id;

  service.clock.set(openedAtMilliseconds + SETUP_STEP_MILLISECONDS);
  assert.equal((await takeTicket(service, agent.token, ticketId)).status, 200);
  service.clock.set(resolvedAtMilliseconds);
  assert.equal((await resolveTicket(service, agent.token, ticketId)).status, 200);
  return ticketId;
}

export async function addAgent(service: ServiceHarness, email: string, password: string): Promise<Account> {
  const app = buildApp({
    config: loadConfig({ AGENT_EMAIL: email, AGENT_PASSWORD: password, LOG_LEVEL: "silent" }),
    db: service.database,
    clock: service.clock,
  });
  try {
    await app.bootstrapAgent();
  } finally {
    await app.rest.app.close();
  }
  const token = await signInToken(service, email, password);
  const row = service.database.prepare("SELECT id FROM users WHERE email = ?").get(email) as { id: string };
  return { id: row.id, token, email, password };
}

async function signInToken(service: ServiceHarness, email: string, password: string): Promise<string> {
  const signedIn = await sendJson(service.baseUrl, SIGN_IN_PATH, jsonBody({ email, password }));
  assert.equal(signedIn.status, 200);
  return (signedIn.body as { token: string }).token;
}

export function openTicket(service: ServiceHarness, token: string, body: unknown): Promise<HttpResponse> {
  return sendRequest(service.baseUrl, {
    method: "POST",
    path: TICKETS_PATH,
    authorization: bearer(token),
    contentType: "application/json",
    body: jsonBody(body),
  });
}

export function addComment(service: ServiceHarness, token: string, ticketId: string, text: string): Promise<HttpResponse> {
  return sendRequest(service.baseUrl, {
    method: "POST",
    path: `${ticketPath(ticketId)}/comments`,
    authorization: bearer(token),
    contentType: "application/json",
    body: jsonBody({ body: text }),
  });
}

export function takeTicket(service: ServiceHarness, token: string, ticketId: string): Promise<HttpResponse> {
  return sendRequest(service.baseUrl, { method: "POST", path: `${ticketPath(ticketId)}/take`, authorization: bearer(token) });
}

export function reopenTicket(service: ServiceHarness, token: string, ticketId: string): Promise<HttpResponse> {
  return sendRequest(service.baseUrl, { method: "POST", path: `${ticketPath(ticketId)}/reopen`, authorization: bearer(token) });
}

export function resolveTicket(service: ServiceHarness, token: string, ticketId: string): Promise<HttpResponse> {
  return sendRequest(service.baseUrl, { method: "POST", path: `${ticketPath(ticketId)}/resolve`, authorization: bearer(token) });
}

export function viewTicket(service: ServiceHarness, token: string | undefined, ticketId: string): Promise<HttpResponse> {
  return sendRequest(service.baseUrl, {
    method: "GET",
    path: ticketPath(ticketId),
    authorization: token === undefined ? undefined : bearer(token),
  });
}

export function listTickets(service: ServiceHarness, token: string, query = ""): Promise<HttpResponse> {
  return sendRequest(service.baseUrl, { method: "GET", path: `${TICKETS_PATH}${query}`, authorization: bearer(token) });
}
