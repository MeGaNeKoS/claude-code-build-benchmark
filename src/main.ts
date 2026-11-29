import type { FastifyBaseLogger } from "fastify";
import { fileURLToPath } from "node:url";
import { buildApp } from "./app.js";
import { ConfigError, loadConfig, type Config } from "./infrastructure/config/config.js";
import {
  applyMigrations,
  openDatabase,
  type DatabaseConnection,
} from "./infrastructure/database/database.js";
import { systemClock } from "./pkg/clock/clock.js";
import type { Housekeeping } from "./server/jobs/housekeeping.js";
import type { RestServer } from "./server/rest/server.js";

const MIGRATIONS_DIRECTORY = fileURLToPath(new URL("../migrations", import.meta.url));
const SHUTDOWN_GRACE_MILLISECONDS = 10_000;

async function stopService(
  rest: RestServer,
  db: DatabaseConnection,
  housekeeping: Housekeeping | undefined,
  logger: FastifyBaseLogger,
): Promise<void> {
  rest.beginShutdown();
  housekeeping?.stop();
  const cutTimer = setTimeout(() => {
    logger.warn("cutting connections still open after the shutdown grace period");
    rest.app.server.closeAllConnections();
  }, SHUTDOWN_GRACE_MILLISECONDS);
  try {
    await rest.app.close();
  } finally {
    clearTimeout(cutTimer);
    db.close();
  }
}

function readConfig(): Config {
  try {
    return loadConfig(process.env);
  } catch (error) {
    if (!(error instanceof ConfigError)) {
      throw error;
    }
    process.stderr.write(`${error.message}\n`);
    process.exit(1);
  }
}

function registerProcessHandlers(
  rest: RestServer,
  db: DatabaseConnection,
  currentHousekeeping: () => Housekeeping | undefined,
): void {
  let shutdown: Promise<void> | undefined;
  const stopOnSignal = (): void => {
    shutdown ??= stopService(rest, db, currentHousekeeping(), rest.app.log).then(
      () => process.exit(0),
      (error: unknown) => {
        rest.app.log.fatal({ err: error }, "shutdown failed");
        process.exit(1);
      },
    );
  };
  const exitOnCrash = (message: string) => (error: unknown) => {
    rest.app.log.fatal({ err: error }, message);
    db.close();
    process.exit(1);
  };
  process.on("SIGTERM", stopOnSignal);
  process.on("SIGINT", stopOnSignal);
  process.on("uncaughtException", exitOnCrash("uncaught exception"));
  process.on("unhandledRejection", exitOnCrash("unhandled rejection"));
}

async function main(): Promise<void> {
  const config = readConfig();
  const db = openDatabase(config.databasePath);
  try {
    const migrationsApplied = applyMigrations(db, MIGRATIONS_DIRECTORY);
    const app = buildApp({ config, db, clock: systemClock });
    const jobs: { housekeeping?: Housekeeping } = {};
    registerProcessHandlers(app.rest, db, () => jobs.housekeeping);
    app.rest.app.log.info({ migrationsApplied }, "migrations checked");
    await app.bootstrapAgent();
    await app.rest.app.listen({ host: config.host, port: config.port });
    jobs.housekeeping = app.startHousekeeping();
  } catch (error) {
    db.close();
    throw error;
  }
}

main().catch((error: unknown) => {
  const message = error instanceof Error ? error.message : String(error);
  process.stderr.write(`${JSON.stringify({ level: "fatal", msg: "start failed", err: message })}\n`);
  process.exit(1);
});
