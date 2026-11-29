import { randomBytes, randomUUID } from "node:crypto";
import type { Config } from "./infrastructure/config/config.js";
import type { DatabaseConnection } from "./infrastructure/database/database.js";
import { createPasswordHasher } from "./infrastructure/password/password.hasher.js";
import type { Clock } from "./pkg/clock/clock.js";
import { createAccountsStore } from "./repositories/accounts/accounts.store.js";
import { createSignInAttempts } from "./services/accounts/accounts.attempts.js";
import { SESSION_TOKEN_BYTES } from "./services/accounts/accounts.session.js";
import { createAccountsService } from "./services/accounts/accounts.service.js";
import type {
  AccountsService,
  EnsureAgentError,
  PasswordHasher,
} from "./services/accounts/accounts.types.js";
import { createTicketsStore } from "./repositories/tickets/tickets.store.js";
import { createTicketsService } from "./services/tickets/tickets.service.js";
import { startHousekeeping, type Housekeeping } from "./server/jobs/housekeeping.js";
import { buildRestServer, type RestServer } from "./server/rest/server.js";

export type AppDependencies = {
  config: Config;
  db: DatabaseConnection;
  clock: Clock;
  hasher?: PasswordHasher;
};

export type App = {
  rest: RestServer;
  bootstrapAgent: () => Promise<void>;
  startHousekeeping: () => Housekeeping;
};

const FIELD_VARIABLES = { email: "AGENT_EMAIL", password: "AGENT_PASSWORD" } as const;

export function buildApp(deps: AppDependencies): App {
  const store = createAccountsStore(deps.db);
  const accounts = createAccountsService({
    users: store,
    sessions: store,
    hasher: deps.hasher ?? createPasswordHasher(),
    attempts: createSignInAttempts(deps.clock),
    clock: deps.clock,
    newId: () => randomUUID(),
    newToken: () => randomBytes(SESSION_TOKEN_BYTES).toString("base64url"),
  });
  const tickets = createTicketsService({
    tickets: createTicketsStore(deps.db),
    clock: deps.clock,
    newId: () => randomUUID(),
  });
  const rest = buildRestServer({
    trustProxy: deps.config.trustProxy,
    logLevel: deps.config.logLevel,
    accounts,
    tickets,
  });
  return {
    rest,
    bootstrapAgent: () => bootstrapAgent(accounts, deps.config),
    startHousekeeping: () => startHousekeeping({ tickets, accounts, logger: rest.app.log }),
  };
}

async function bootstrapAgent(accounts: AccountsService, config: Config): Promise<void> {
  const result = await accounts.ensureAgent({ email: config.agentEmail, password: config.agentPassword });
  if (!result.ok) {
    throw new Error(agentRefusalMessage(result.error));
  }
}

function agentRefusalMessage(error: EnsureAgentError): string {
  switch (error.kind) {
    case "invalid_fields":
      return error.violations
        .map((fieldViolation) => `${FIELD_VARIABLES[fieldViolation.field]} ${fieldViolation.violation.detail}`)
        .join("; ");
    case "email_belongs_to_customer":
      return "AGENT_EMAIL belongs to a customer account";
    case "overloaded":
      return "AGENT_PASSWORD could not be hashed: the service is busy";
  }
}
