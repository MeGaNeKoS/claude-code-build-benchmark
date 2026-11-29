import type { Config } from "./infrastructure/config/config.js";
import type { DatabaseConnection } from "./infrastructure/database/database.js";
import type { Clock } from "./pkg/clock/clock.js";
import { buildRestServer, type RestServer } from "./server/rest/server.js";

export type AppDependencies = {
  config: Config;
  db: DatabaseConnection;
  clock: Clock;
};

export function buildApp(deps: AppDependencies): RestServer {
  return buildRestServer({
    trustProxy: deps.config.trustProxy,
    logLevel: deps.config.logLevel,
  });
}
