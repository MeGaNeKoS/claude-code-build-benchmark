import type { FastifyInstance } from "fastify";
import { z } from "zod";
import { parseEmail, parsePassword } from "../../services/accounts/accounts.rules.js";
import type {
  AccountsError,
  AccountsService,
  RuleViolation,
  SignUpInput,
  User,
} from "../../services/accounts/accounts.types.js";
import {
  INVALID_FIELDS_DETAIL,
  NOT_OBJECT_BODY_ERROR,
  writeProblem,
  type FieldError,
  type ProblemCategoryCode,
} from "./problem.js";

const SIGN_UP_PATH = "/auth/signup";
const CREATED_STATUS = 201;

const signUpBodyObject = z.object({ email: z.unknown().optional(), password: z.unknown().optional() });

type FieldResult<Value> = { ok: true; value: Value } | { ok: false; error: FieldError };

type SignUpDecoding = { ok: true; input: SignUpInput } | { ok: false; errors: FieldError[] };

export function registerAccountRoutes(app: FastifyInstance, accounts: AccountsService): void {
  app.post(SIGN_UP_PATH, async (request, reply) => {
    const decoding = decodeSignUpBody(request.body);
    if (!decoding.ok) {
      return writeProblem(reply, {
        code: "request_invalid",
        requestId: request.id,
        detail: INVALID_FIELDS_DETAIL,
        errors: decoding.errors,
      });
    }
    const result = await accounts.signUp(decoding.input);
    if (!result.ok) {
      return writeProblem(reply, { code: categoryForAccountsError(result.error), requestId: request.id });
    }
    return reply.code(CREATED_STATUS).send(userResponse(result.user));
  });
}

function decodeSignUpBody(body: unknown): SignUpDecoding {
  const shape = signUpBodyObject.safeParse(body);
  if (!shape.success) {
    return { ok: false, errors: [NOT_OBJECT_BODY_ERROR] };
  }
  const { email, password } = shape.data;
  const decodedEmail = decodeField("email", email, parseEmail);
  const decodedPassword = decodeField("password", password, parsePassword);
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

function categoryForAccountsError(error: AccountsError): ProblemCategoryCode {
  switch (error.kind) {
    case "email_taken":
      return "email_taken";
    case "overloaded":
      return "overloaded";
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
