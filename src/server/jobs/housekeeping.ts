import type { FastifyBaseLogger } from "fastify";
import type { AccountsService } from "../../services/accounts/accounts.types.js";
import type { TicketsService } from "../../services/tickets/tickets.types.js";

const HOUSEKEEPING_INTERVAL_MILLISECONDS = 60_000;

export type Housekeeping = {
  stop(): void;
};

export type HousekeepingDependencies = {
  tickets: TicketsService;
  accounts: AccountsService;
  logger: FastifyBaseLogger;
};

export function startHousekeeping(deps: HousekeepingDependencies): Housekeeping {
  runHousekeeping(deps);
  const timer = setInterval(() => runHousekeeping(deps), HOUSEKEEPING_INTERVAL_MILLISECONDS);
  return {
    stop: () => clearInterval(timer),
  };
}

function runHousekeeping(deps: HousekeepingDependencies): void {
  try {
    const closed = deps.tickets.closeExpiredTickets();
    const purged = deps.accounts.purgeExpiredSessions();
    deps.logger.info({ closed, purged }, "housekeeping ran");
  } catch (error) {
    deps.logger.error({ err: error }, "housekeeping run failed");
  }
}
