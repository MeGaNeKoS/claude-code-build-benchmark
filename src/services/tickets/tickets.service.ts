import type { Actor } from "../accounts/accounts.types.js";
import type { Clock } from "../../pkg/clock/clock.js";
import { canSeeTicket } from "./tickets.rules.js";
import type {
  ListTicketsRequest,
  ListTicketsResult,
  OpenTicket,
  OpenTicketInput,
  OpenTicketResult,
  Ticket,
  TicketId,
  TicketPosition,
  TicketsService,
  TicketStore,
  ViewTicketResult,
} from "./tickets.types.js";

export type TicketsDependencies = {
  tickets: TicketStore;
  clock: Clock;
  newId: () => TicketId;
};

export function createTicketsService(deps: TicketsDependencies): TicketsService {
  return {
    openTicket: (actor, input) => openTicket(deps, actor, input),
    listTickets: (actor, request) => listTickets(deps, actor, request),
    viewTicket: (actor, ticketId) => viewTicket(deps, actor, ticketId),
  };
}

function viewTicket(deps: TicketsDependencies, actor: Actor, ticketId: TicketId): ViewTicketResult {
  const ticket = deps.tickets.findTicket(ticketId);
  if (ticket === undefined || !canSeeTicket(actor, ticket)) {
    return { ok: false, error: { kind: "ticket_not_found" } };
  }
  return { ok: true, ticket, comments: deps.tickets.listComments(ticket.id) };
}

function listTickets(deps: TicketsDependencies, actor: Actor, request: ListTicketsRequest): ListTicketsResult {
  const scope = actor.role === "customer" ? { ownerId: actor.userId } : {};
  const page = deps.tickets.listPage({ ...scope, limit: request.limit, after: request.after });
  return { items: page.items, next: page.more ? positionAfter(page.items) : null };
}

function positionAfter(items: Ticket[]): TicketPosition {
  const last = items.at(-1);
  if (last === undefined) {
    throw new Error("a page that has more tickets must hold at least one ticket");
  }
  return { createdAt: last.createdAt, id: last.id };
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
