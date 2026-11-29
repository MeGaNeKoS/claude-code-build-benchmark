import { characterCount } from "../accounts/accounts.rules.js";
import type { RuleViolation } from "../accounts/accounts.types.js";
import type { Description, Title } from "./tickets.types.js";

const TITLE_MAX_CHARACTERS = 200;
const DESCRIPTION_MAX_CHARACTERS = 10_000;

export function parseTitle(raw: string): Title | RuleViolation {
  const trimmed = raw.trim();
  if (trimmed.length === 0) {
    return { code: "empty", detail: "the title is empty" };
  }
  if (characterCount(trimmed) > TITLE_MAX_CHARACTERS) {
    return { code: "too_long", detail: `the title is longer than ${TITLE_MAX_CHARACTERS} characters` };
  }
  return trimmed as Title;
}

export function parseDescription(raw: string): Description | RuleViolation {
  const trimmed = raw.trim();
  if (trimmed.length === 0) {
    return { code: "empty", detail: "the description is empty" };
  }
  if (characterCount(trimmed) > DESCRIPTION_MAX_CHARACTERS) {
    return {
      code: "too_long",
      detail: `the description is longer than ${DESCRIPTION_MAX_CHARACTERS} characters`,
    };
  }
  return trimmed as Description;
}
