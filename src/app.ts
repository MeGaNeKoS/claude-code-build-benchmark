import { randomUUID } from "node:crypto";
import type { Config } from "./infrastructure/config/config.js";
import type { DatabaseConnection } from "./infrastructure/database/database.js";
import { createPasswordHasher } from "./infrastructure/password/password.hasher.js";
import type { Clock } from "./pkg/clock/clock.js";
import { createAccountsStore } from "./repositories/accounts/accounts.store.js";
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
  const accounts = createAccountsService({
    users: createAccountsStore(deps.db),
    hasher: deps.hasher ?? createPasswordHasher(),
    clock: deps.clock,
    newId: () => randomUUID(),
  });
  return buildRestServer({
    trustProxy: deps.config.trustProxy,
    logLevel: deps.config.logLevel,
    accounts,
  });
}
