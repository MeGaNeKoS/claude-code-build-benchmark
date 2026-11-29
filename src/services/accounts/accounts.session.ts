import { createHash } from "node:crypto";

export const SESSION_LIFETIME_MILLISECONDS = 24 * 60 * 60 * 1000;
export const SESSION_TOKEN_BYTES = 32;

export function hashSessionToken(token: string): string {
  return createHash("sha256").update(token).digest("hex");
}
