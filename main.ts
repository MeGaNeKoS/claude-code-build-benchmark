import { randomBytes, randomUUID } from "node:crypto"
import { once } from "node:events"
import { DatabaseSync } from "node:sqlite"
import { dirname, resolve } from "node:path"
import { fileURLToPath } from "node:url"
import { readSettings } from "./infrastructure/config/settings.js"
import { openDatabase } from "./infrastructure/sqlite/database.js"
import { passwordCrypto } from "./infrastructure/crypto/passwords.js"
import { logger } from "./pkg/logging/logger.js"
import { createAccountsRepository } from "./repositories/accounts/accounts.js"
import { createTicketsRepository } from "./repositories/tickets/tickets.js"
import { createMaintenanceRunner } from "./server/maintenance/runner.js"
import { createAccountService } from "./services/accounts/service.js"
import { parseEmail } from "./services/accounts/credentials.js"
import { createTicketService } from "./services/tickets/service.js"
import { createRestServer } from "./server/rest/server.js"

const SHUTDOWN_DRAIN_MS = 15000
const ENTRY_DIRECTORY = dirname(fileURLToPath(import.meta.url))

async function main(): Promise<void> {
  const settings = readSettings(process.env)
  const agentEmail = parseEmail(settings.agentEmail)
  const database = await openDatabase(settings.databasePath, resolve(ENTRY_DIRECTORY, "migrations"))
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
  await accounts.provisionAgent(settings.agentPassword)
  const tickets = createTicketService({
    repository: createTicketsRepository(database),
    clock: { now: Date.now },
    ids: { next: randomUUID },
  })
  const maintenance = createMaintenanceRunner(accounts, tickets, logger)
  maintenance.start()
  const server = createRestServer(logger, accounts, tickets, () => probeDatabase(database))
  server.listen(settings.port, settings.host)
  await once(server, "listening")
  logger.info("service_started", { host: settings.host, port: settings.port })

  let shuttingDown = false
  const shutdown = async (signal: string): Promise<void> => {
    if (shuttingDown) return
    shuttingDown = true
    maintenance.stop()
    logger.info("service_stopping", { signal })
    const closed = new Promise<void>((resolveClose) => server.close(() => resolveClose()))
    const deadline = setTimeout(() => server.closeAllConnections(), SHUTDOWN_DRAIN_MS)
    deadline.unref()
    await closed
    clearTimeout(deadline)
    database.close()
  }

  process.once("SIGINT", () => void shutdown("SIGINT"))
  process.once("SIGTERM", () => void shutdown("SIGTERM"))
}

function probeDatabase(database: DatabaseSync): boolean {
  try {
    database.prepare("SELECT 1").get()
    return true
  } catch {
    return false
  }
}

main().catch((error: unknown) => {
  logger.error("startup_failed", { cause: error instanceof Error ? error.name : "unknown" })
  process.exitCode = 1
})
