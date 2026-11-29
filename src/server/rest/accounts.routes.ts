import type { FastifyInstance } from "fastify";
import { z } from "zod";
import { parseEmail, parsePassword, parseSignInPassword } from "../../services/accounts/accounts.rules.js";
import type {
  AccountsError,
  AccountsService,
  Email,
  RuleViolation,
  User,
} from "../../services/accounts/accounts.types.js";
import {
  INVALID_FIELDS_DETAIL,
  NOT_OBJECT_BODY_ERROR,
  writeProblem,
  type FieldError,
  type ProblemRequest,
} from "./problem.js";

const SIGN_UP_PATH = "/auth/signup";
const SIGN_IN_PATH = "/auth/signin";
const CREATED_STATUS = 201;
const OK_STATUS = 200;
const OVERLOADED_RETRY_AFTER_SECONDS = 1;

const credentialsBodyObject = z.object({ email: z.unknown().optional(), password: z.unknown().optional() });

type FieldResult<Value> = { ok: true; value: Value } | { ok: false; error: FieldError };

type CredentialsDecoding<Password extends string> =
  | { ok: true; input: { email: Email; password: Password } }
  | { ok: false; errors: FieldError[] };

export function registerAccountRoutes(app: FastifyInstance, accounts: AccountsService): void {
  app.post(SIGN_UP_PATH, async (request, reply) => {
    const decoding = decodeCredentials(request.body, parsePassword);
    if (!decoding.ok) {
      return writeProblem(reply, invalidRequestProblem(request.id, decoding.errors));
    }
    const result = await accounts.signUp(decoding.input);
    if (!result.ok) {
      return writeProblem(reply, problemForAccountsError(result.error, request.id));
    }
    return reply.code(CREATED_STATUS).send(userResponse(result.user));
  });

  app.post(SIGN_IN_PATH, async (request, reply) => {
    const decoding = decodeCredentials(request.body, parseSignInPassword);
    if (!decoding.ok) {
      return writeProblem(reply, invalidRequestProblem(request.id, decoding.errors));
    }
    const result = await accounts.signIn(decoding.input);
    if (!result.ok) {
      return writeProblem(reply, problemForAccountsError(result.error, request.id));
    }
    return reply.code(OK_STATUS).send({
      token: result.token,
      expiresAt: new Date(result.expiresAt).toISOString(),
    });
  });
}

function decodeCredentials<Password extends string>(
  body: unknown,
  parsePasswordField: (text: string) => Password | RuleViolation,
): CredentialsDecoding<Password> {
  const shape = credentialsBodyObject.safeParse(body);
  if (!shape.success) {
    return { ok: false, errors: [NOT_OBJECT_BODY_ERROR] };
  }
  const decodedEmail = decodeField("email", shape.data.email, parseEmail);
  const decodedPassword = decodeField("password", shape.data.password, parsePasswordField);
  if (decodedEmail.ok && decodedPassword.ok) {
    return { ok: true, input: { email: decodedEmail.value, password: decodedPassword.value } };
  }
  return {
    ok: false,
    errors: [decodedEmail, decodedPassword].flatMap((field) => (field.ok ? [] : [field.error])),
  };
}

function decodeField<Value extends string>(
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

function notStringError(field: string, raw: unknown): FieldError {
  if (raw === undefined) {
    return { field, code: "required", detail: `${field} is required` };
  }
  return { field, code: "not_string", detail: `${field} must be a string` };
}

function invalidRequestProblem(requestId: string, errors: FieldError[]): ProblemRequest {
  return { code: "request_invalid", requestId, detail: INVALID_FIELDS_DETAIL, errors };
}

function problemForAccountsError(error: AccountsError, requestId: string): ProblemRequest {
  switch (error.kind) {
    case "email_taken":
      return { code: "email_taken", requestId };
    case "overloaded":
      return { code: "overloaded", requestId, retryAfterSeconds: OVERLOADED_RETRY_AFTER_SECONDS };
    case "invalid_credentials":
      return { code: "invalid_credentials", requestId };
    case "too_many_attempts":
      return { code: "too_many_attempts", requestId, retryAfterSeconds: error.retryAfterSeconds };
  }
}

function userResponse(user: User): { id: string; email: string; role: string; createdAt: string } {
  return {
    id: user.id,
    email: user.email,
    role: user.role,
    createdAt: new Date(user.createdAt).toISOString(),
  };
}
