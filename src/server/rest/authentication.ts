import type { FastifyRequest, onRequestAsyncHookHandler } from "fastify";
import type { Actor, AccountsService } from "../../services/accounts/accounts.types.js";
import { writeProblem, type ProblemCategoryCode, type ProblemRequest } from "./problem.js";

const BEARER_PATTERN = /^Bearer (\S+)$/i;
const REJECTED_TOKEN_DETAIL = "the bearer token is unknown or has expired";

declare module "fastify" {
  interface FastifyRequest {
    actor: Actor | null;
  }
}

type AuthenticationOutcome = { ok: true; actor: Actor } | { ok: false; problem: ProblemRequest };

export function requireActor(accounts: AccountsService): onRequestAsyncHookHandler {
  return async (request, reply) => {
    const outcome = authenticateRequest(request, accounts);
    if (!outcome.ok) {
      return writeProblem(reply, outcome.problem);
    }
    request.actor = outcome.actor;
  };
}

export function actorOf(request: FastifyRequest): Actor {
  if (request.actor === null) {
    throw new Error("a route that needs an actor ran without one: requireActor was not applied");
  }
  return request.actor;
}

export function authenticateRequest(request: FastifyRequest, accounts: AccountsService): AuthenticationOutcome {
  const header = request.headers.authorization;
  if (header === undefined) {
    return refused(request, "authorization_required");
  }
  const token = BEARER_PATTERN.exec(header)?.[1];
  if (token === undefined) {
    return refused(request, "authorization_invalid");
  }
  const result = accounts.authenticate(token);
  if (!result.ok) {
    return { ok: false, problem: { code: "authorization_invalid", requestId: request.id, detail: REJECTED_TOKEN_DETAIL } };
  }
  return { ok: true, actor: result.actor };
}

function refused(request: FastifyRequest, code: ProblemCategoryCode): AuthenticationOutcome {
  return { ok: false, problem: { code, requestId: request.id } };
}
