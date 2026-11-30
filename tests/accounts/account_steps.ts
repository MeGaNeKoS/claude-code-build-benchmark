import assert from "node:assert/strict";
import { openDatabase } from "../../src/infrastructure/database/database.js";
import type { HttpResponse } from "../service/service.harness.js";
import { databasePathIn, postJson, type ProgramProcess } from "../service/program.process.js";

const SIGN_UP_PATH = "/auth/signup";
const SIGN_IN_PATH = "/auth/signin";
const TICKETS_PATH = "/tickets";
const TICKET_TITLE = "Printer jams";
const TICKET_DESCRIPTION = "The printer on floor two jams.";

export function bearer(token: string): string {
  return `Bearer ${token}`;
}

export function tokenOf(response: HttpResponse): string {
  return (response.body as { token: string }).token;
}

export async function signUpAndSignIn(program: ProgramProcess, email: string, password: string): Promise<string> {
  const created = await postJson(program, SIGN_UP_PATH, { email, password });
  assert.equal(created.status, 201);
  const signedIn = await postJson(program, SIGN_IN_PATH, { email, password });
  assert.equal(signedIn.status, 200);
  return tokenOf(signedIn);
}

export async function openTicket(program: ProgramProcess, token: string): Promise<string> {
  const created = await postJson(
    program,
    TICKETS_PATH,
    { title: TICKET_TITLE, description: TICKET_DESCRIPTION },
    bearer(token),
  );
  assert.equal(created.status, 201);
  return (created.body as { id: string }).id;
}

export function usersWithEmail(directory: string, email: string): { role: string }[] {
  const database = openDatabase(databasePathIn(directory));
  try {
    return database.prepare("SELECT role FROM users WHERE email = ? ORDER BY id").all(email) as { role: string }[];
  } finally {
    database.close();
  }
}
