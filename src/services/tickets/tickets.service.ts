import type { Actor } from "../accounts/accounts.types.js";
import type { Clock } from "../../pkg/clock/clock.js";
import type {
  OpenTicket,
  OpenTicketInput,
  OpenTicketResult,
  TicketId,
  TicketsService,
  TicketStore,
} from "./tickets.types.js";

export type TicketsDependencies = {
  tickets: TicketStore;
  clock: Clock;
  newId: () => TicketId;
};

export function createTicketsService(deps: TicketsDependencies): TicketsService {
  return {
    openTicket: (actor, input) => openTicket(deps, actor, input),
  };
}

function openTicket(deps: TicketsDependencies, actor: Actor, input: OpenTicketInput): OpenTicketResult {
  if (actor.role !== "customer") {
    return { ok: false, error: { kind: "customers_only" } };
  }
  const now = deps.clock.nowMilliseconds();
  const ticket: OpenTicket = {
    id: deps.newId(),
    title: input.title,
    description: input.description,
    ownerId: actor.userId,
    status: "open",
    assigneeId: null,
    resolvedAt: null,
    createdAt: now,
    updatedAt: now,
  };
  deps.tickets.insertTicket(ticket);
  return { ok: true, ticket };
}
