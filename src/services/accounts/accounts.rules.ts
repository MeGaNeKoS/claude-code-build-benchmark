import type { Email, Password, RuleViolation } from "./accounts.types.js";

const EMAIL_MAX_CHARACTERS = 254;
const EMAIL_PATTERN = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
const PASSWORD_MIN_CHARACTERS = 12;
const PASSWORD_MAX_CHARACTERS = 128;

export function characterCount(text: string): number {
  return Array.from(text).length;
}

export function parseEmail(raw: string): Email | RuleViolation {
  const normalized = raw.trim().toLowerCase();
  if (characterCount(normalized) > EMAIL_MAX_CHARACTERS) {
    return { code: "too_long", detail: `the email is longer than ${EMAIL_MAX_CHARACTERS} characters` };
  }
  if (!EMAIL_PATTERN.test(normalized)) {
    return { code: "invalid_address", detail: "the email is not a valid address" };
  }
  return normalized as Email;
}

export function parsePassword(raw: string): Password | RuleViolation {
  const length = characterCount(raw);
  if (length < PASSWORD_MIN_CHARACTERS) {
    return { code: "too_short", detail: `the password is shorter than ${PASSWORD_MIN_CHARACTERS} characters` };
  }
  if (length > PASSWORD_MAX_CHARACTERS) {
    return { code: "too_long", detail: `the password is longer than ${PASSWORD_MAX_CHARACTERS} characters` };
  }
  return raw as Password;
}

export function parseSignInPassword(raw: string): string | RuleViolation {
  if (raw.length === 0) {
    return { code: "empty", detail: "the password is empty" };
  }
  if (characterCount(raw) > PASSWORD_MAX_CHARACTERS) {
    return { code: "too_long", detail: `the password is longer than ${PASSWORD_MAX_CHARACTERS} characters` };
  }
  return raw;
}
