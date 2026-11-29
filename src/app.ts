import { randomBytes, randomUUID } from "node:crypto";
import type { Config } from "./infrastructure/config/config.js";
import type { DatabaseConnection } from "./infrastructure/database/database.js";
import { createPasswordHasher } from "./infrastructure/password/password.hasher.js";
import type { Clock } from "./pkg/clock/clock.js";
import { createAccountsStore } from "./repositories/accounts/accounts.store.js";
import { createSignInAttempts } from "./services/accounts/accounts.attempts.js";
import { SESSION_TOKEN_BYTES } from "./services/accounts/accounts.session.js";
import { createAccountsService } from "./services/accounts/accounts.service.js";
import type { PasswordHasher } from "./services/accounts/accounts.types.js";
import { buildRestServer, type RestServer } from "./server/rest/server.js";

export type AppDependencies = {
  config: Config;
  db: DatabaseConnection;
  clock: Clock;
  hasher?: PasswordHasher;
};

export function buildApp(deps: AppDependencies): RestServer {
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
  return buildRestServer({
    trustProxy: deps.config.trustProxy,
    logLevel: deps.config.logLevel,
    accounts,
  });
}
