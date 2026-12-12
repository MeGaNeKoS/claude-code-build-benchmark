import type { Logger } from "../../pkg/logging/logger.js"
import type { AccountService } from "../../services/accounts/service.js"
import type { createTicketService } from "../../services/tickets/service.js"

const MAINTENANCE_INTERVAL_MS = 30000

type TicketService = ReturnType<typeof createTicketService>

export function createMaintenanceRunner(accounts: AccountService, tickets: TicketService, logger: Logger) {
  let interval: NodeJS.Timeout | null = null

  function start(): void {
    runMaintenancePass(accounts, tickets, logger)
    interval = setInterval(() => runMaintenancePass(accounts, tickets, logger), MAINTENANCE_INTERVAL_MS)
    interval.unref()
  }

  function stop(): void {
    if (interval === null) return
    clearInterval(interval)
    interval = null
  }

  return { start, stop }
}

function runMaintenancePass(accounts: AccountService, tickets: TicketService, logger: Logger): void {
  try {
    const expiry = tickets.expireDue()
    for (const failure of expiry.failures) logger.error("ticket_expiry_failed", { ticket_id: failure.ticketId, attempts: failure.attempts, cause: failure.cause })
    logger.info("ticket_expiry_pass", { closed: expiry.closed, failed: expiry.failures.length })
  } catch (error) {
    logger.error("ticket_expiry_pass_failed", { cause: safeCause(error) })
  }

  try {
    const pruned = accounts.pruneExpired()
    logger.info("account_records_pruned", { sessions: pruned.sessions, quotas: pruned.quotas })
  } catch (error) {
    logger.error("account_prune_failed", { cause: safeCause(error) })
  }
}

function safeCause(error: unknown): string {
  if (typeof error !== "object" || error === null) return "unknown"
  const code = Reflect.get(error, "code")
  return typeof code === "string" ? code : error instanceof Error ? error.name : "unknown"
}
