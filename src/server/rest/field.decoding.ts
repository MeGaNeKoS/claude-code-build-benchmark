import { z } from "zod";
import type { RuleViolation } from "../../services/accounts/accounts.types.js";
import { INVALID_FIELDS_DETAIL, type FieldError, type ProblemRequest } from "./problem.js";

export type FieldResult<Value> = { ok: true; value: Value } | { ok: false; error: FieldError };

export function decodeField<Value extends string>(
  field: string,
  raw: unknown,
  parse: (text: string) => Value | RuleViolation,
): FieldResult<Value> {
  const text = z.string().safeParse(raw);
  if (!text.success) {
    return { ok: false, error: notStringError(field, raw) };
  }
  const parsed = parse(text.data);
  if (typeof parsed === "string") {
    return { ok: true, value: parsed };
  }
  return { ok: false, error: { field, code: parsed.code, detail: parsed.detail } };
}

export function notStringError(field: string, raw: unknown): FieldError {
  if (raw === undefined) {
    return { field, code: "required", detail: `${field} is required` };
  }
  return { field, code: "not_string", detail: `${field} must be a string` };
}

export function invalidRequestProblem(requestId: string, errors: FieldError[]): ProblemRequest {
  return { code: "request_invalid", requestId, detail: INVALID_FIELDS_DETAIL, errors };
}
