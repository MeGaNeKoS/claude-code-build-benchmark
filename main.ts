import { once } from "node:events"
import { dirname, resolve } from "node:path"
import { fileURLToPath } from "node:url"
import { readSettings } from "./infrastructure/config/settings.js"
import { openDatabase } from "./infrastructure/sqlite/database.js"
import { logger } from "./pkg/logging/logger.js"
import { createRestServer } from "./server/rest/server.js"

const SHUTDOWN_DRAIN_MS = 15000
const ENTRY_DIRECTORY = dirname(fileURLToPath(import.meta.url))

async function main(): Promise<void> {
  const settings = readSettings(process.env)
  const database = await openDatabase(settings.databasePath, resolve(ENTRY_DIRECTORY, "migrations"))
  const server = createRestServer(logger)
  server.listen(settings.port, settings.host)
  await once(server, "listening")
  logger.info("service_started", { host: settings.host, port: settings.port })

  let shuttingDown = false
  const shutdown = async (signal: string): Promise<void> => {
    if (shuttingDown) return
    shuttingDown = true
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

main().catch((error: unknown) => {
  logger.error("startup_failed", { cause: error instanceof Error ? error.name : "unknown" })
  process.exitCode = 1
})
