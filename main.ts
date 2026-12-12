import { randomBytes, randomUUID } from "node:crypto"
import { once } from "node:events"
import { dirname, resolve } from "node:path"
import { fileURLToPath } from "node:url"
import { readSettings } from "./infrastructure/config/settings.js"
import { DatabaseStartupError, isDatabaseReady, openDatabase } from "./infrastructure/sqlite/database.js"
import { passwordCrypto } from "./infrastructure/crypto/passwords.js"
import { logger } from "./pkg/logging/logger.js"
import { createAccountsRepository } from "./repositories/accounts/accounts.js"
import { createTicketsRepository } from "./repositories/tickets/tickets.js"
import { createMaintenanceRunner } from "./server/maintenance/runner.js"
import { createAccountService } from "./services/accounts/service.js"
import { parseEmail } from "./services/accounts/credentials.js"
import { createTicketService } from "./services/tickets/service.js"
import { AccountError } from "./services/accounts/errors.js"
import { createRestServer } from "./server/rest/server.js"

const SHUTDOWN_DRAIN_MS = 15000
const ENTRY_DIRECTORY = dirname(fileURLToPath(import.meta.url))

async function main(): Promise<void> {
  let phase: StartupPhase = "configuration"
  let database: Awaited<ReturnType<typeof openDatabase>> | null = null
  let maintenance: ReturnType<typeof createMaintenanceRunner> | null = null
  let server: ReturnType<typeof createRestServer> | null = null
  let shuttingDown = false
  try {
    const settings = readSettings(process.env)
    const agentEmail = parseEmail(settings.agentEmail)
    phase = "database"
    database = await openDatabase(settings.databasePath, resolve(ENTRY_DIRECTORY, "migrations"))
    const repository = createAccountsRepository(database)
    const dummyDigest = await passwordCrypto.hashPassword(randomBytes(32).toString("hex"))
    const accounts = createAccountService({
      repository,
      crypto: passwordCrypto,
      clock: { now: Date.now },
      ids: { next: randomUUID },
      agentEmail,
      dummyDigest,
    })
    phase = "agent_bootstrap"
    await accounts.provisionAgent(settings.agentPassword)
    const tickets = createTicketService({
      repository: createTicketsRepository(database),
      clock: { now: Date.now },
      ids: { next: randomUUID },
    })
    maintenance = createMaintenanceRunner(accounts, tickets, logger)
    maintenance.start()
    server = createRestServer(logger, accounts, tickets, () => !shuttingDown && database !== null && isDatabaseReady(database))
    phase = "listen"
    server.listen(settings.port, settings.host)
    await once(server, "listening")
    phase = "running"
    logger.info("service_started", { host: settings.host, port: settings.port })

    const shutdown = async (signal: string): Promise<void> => {
      if (shuttingDown) return
      shuttingDown = true
      maintenance?.stop()
      logger.info("service_stopping", { signal })
      const closed = new Promise<void>((resolveClose) => server?.close(() => resolveClose()))
      const deadline = setTimeout(() => server?.closeAllConnections(), SHUTDOWN_DRAIN_MS)
      deadline.unref()
      await closed
      clearTimeout(deadline)
      database?.close()
    }

    process.once("SIGINT", () => void shutdown("SIGINT"))
    process.once("SIGTERM", () => void shutdown("SIGTERM"))
  } catch (error) {
    maintenance?.stop()
    if (server?.listening) {
      const closed = new Promise<void>((resolveClose) => server?.close(() => resolveClose()))
      server.closeAllConnections()
      await closed
    }
    database?.close()
    logger.error("startup_failed", { reason: startupReason(phase, error) })
    process.exitCode = 1
  }
}

type StartupPhase = "configuration" | "database" | "agent_bootstrap" | "listen" | "running"

function startupReason(phase: StartupPhase, error: unknown): string {
  if (phase === "configuration") return "invalid_configuration"
  if (phase === "database" && error instanceof DatabaseStartupError) return error.reason
  if (phase === "database") return "database_open_failed"
  if (phase === "agent_bootstrap" && error instanceof AccountError && error.code === "agent_identity_conflict") return "agent_bootstrap_conflict"
  if (phase === "agent_bootstrap") return "agent_bootstrap_failed"
  if (phase === "listen") return "listen_failed"
  return "startup_failed"
}

void main()
