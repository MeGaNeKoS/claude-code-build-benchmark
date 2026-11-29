import { characterCount } from "../accounts/accounts.rules.js";
import type { Actor, RuleViolation } from "../accounts/accounts.types.js";
import type { CommentBody, Description, PageSize, Ticket, Title } from "./tickets.types.js";

const TITLE_MAX_CHARACTERS = 200;
const DESCRIPTION_MAX_CHARACTERS = 10_000;
const COMMENT_BODY_MAX_CHARACTERS = 5_000;
const PAGE_SIZE_DEFAULT = 20;
const PAGE_SIZE_MIN = 1;
const PAGE_SIZE_MAX = 100;
const WHOLE_NUMBER_PATTERN = /^\d+$/;

export function parsePageSize(raw: string | undefined): PageSize | RuleViolation {
  if (raw === undefined) {
    return PAGE_SIZE_DEFAULT as PageSize;
  }
  if (!WHOLE_NUMBER_PATTERN.test(raw)) {
    return { code: "not_whole_number", detail: "limit must be a whole number" };
  }
  const size = Number(raw);
  if (size < PAGE_SIZE_MIN || size > PAGE_SIZE_MAX) {
    return { code: "out_of_range", detail: `limit must be from ${PAGE_SIZE_MIN} to ${PAGE_SIZE_MAX}` };
  }
  return size as PageSize;
}

export function canSeeTicket(actor: Actor, ticket: Ticket): boolean {
  return actor.role === "agent" || ticket.ownerId === actor.userId;
}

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

export function parseCommentBody(raw: string): CommentBody | RuleViolation {
  const trimmed = raw.trim();
  if (trimmed.length === 0) {
    return { code: "empty", detail: "the body is empty" };
  }
  if (characterCount(trimmed) > COMMENT_BODY_MAX_CHARACTERS) {
    return {
      code: "too_long",
      detail: `the body is longer than ${COMMENT_BODY_MAX_CHARACTERS} characters`,
    };
  }
  return trimmed as CommentBody;
}
