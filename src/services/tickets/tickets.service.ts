import type { Actor } from "../accounts/accounts.types.js";
import type { Clock } from "../../pkg/clock/clock.js";
import { canSeeTicket } from "./tickets.rules.js";
import { transitionTicket } from "./tickets.transitions.js";
import type {
  AddCommentInput,
  AddCommentResult,
  ChangeTicketResult,
  Comment,
  TicketEvent,
  ListTicketsRequest,
  ListTicketsResult,
  OpenTicket,
  OpenTicketInput,
  OpenTicketResult,
  Ticket,
  TicketId,
  TicketPosition,
  TicketRefusal,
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
    addComment: (actor, ticketId, input) => addComment(deps, actor, ticketId, input),
    takeTicket: (actor, ticketId) => changeTicketState(deps, actor, ticketId, { kind: "take" }),
    resolveTicket: (actor, ticketId) => changeTicketState(deps, actor, ticketId, { kind: "resolve" }),
    reopenTicket: (actor, ticketId) => changeTicketState(deps, actor, ticketId, { kind: "reopen" }),
  };
}

type ChangeAttempt = ChangeTicketResult | "stale";

function changeTicketState(
  deps: TicketsDependencies,
  actor: Actor,
  ticketId: TicketId,
  event: TicketEvent,
): ChangeTicketResult {
  const firstAttempt = attemptChange(deps, actor, ticketId, event);
  if (firstAttempt !== "stale") {
    return firstAttempt;
  }
  const secondAttempt = attemptChange(deps, actor, ticketId, event);
  if (secondAttempt === "stale") {
    throw new Error(`${event.kind} of ticket ${ticketId} found the ticket changed on both attempts`);
  }
  return secondAttempt;
}

function attemptChange(
  deps: TicketsDependencies,
  actor: Actor,
  ticketId: TicketId,
  event: TicketEvent,
): ChangeAttempt {
  const ticket = findVisibleTicket(deps, actor, ticketId);
  if (ticket === undefined) {
    return { ok: false, error: { kind: "ticket_not_found" } };
  }
  const decision = transitionTicket(ticket, event, actor, deps.clock.nowMilliseconds());
  switch (decision.kind) {
    case "changed":
      return writeChanged(deps, ticket, decision.ticket);
    case "refused":
      return { ok: false, error: decision.refusal };
    case "refused_and_closed":
      return writeRefusedAndClosed(deps, ticket, decision.closed, decision.refusal);
  }
}

function writeChanged(deps: TicketsDependencies, previous: Ticket, next: Ticket): ChangeAttempt {
  if (deps.tickets.applyTransition(previous, next) === "stale") {
    return "stale";
  }
  return { ok: true, ticket: next, comments: deps.tickets.listComments(next.id) };
}

function writeRefusedAndClosed(
  deps: TicketsDependencies,
  previous: Ticket,
  closed: Ticket,
  refusal: TicketRefusal,
): ChangeAttempt {
  if (deps.tickets.applyTransition(previous, closed) === "stale") {
    return "stale";
  }
  return { ok: false, error: refusal };
}

function viewTicket(deps: TicketsDependencies, actor: Actor, ticketId: TicketId): ViewTicketResult {
  const ticket = findVisibleTicket(deps, actor, ticketId);
  if (ticket === undefined) {
    return { ok: false, error: { kind: "ticket_not_found" } };
  }
  return { ok: true, ticket, comments: deps.tickets.listComments(ticket.id) };
}

function addComment(
  deps: TicketsDependencies,
  actor: Actor,
  ticketId: TicketId,
  input: AddCommentInput,
): AddCommentResult {
  const ticket = findVisibleTicket(deps, actor, ticketId);
  if (ticket === undefined) {
    return { ok: false, error: { kind: "ticket_not_found" } };
  }
  const comment: Comment = {
    id: deps.newId(),
    ticketId: ticket.id,
    authorId: actor.userId,
    authorRole: actor.role,
    body: input.body,
    createdAt: deps.clock.nowMilliseconds(),
  };
  deps.tickets.insertComment(comment);
  return { ok: true, comment };
}

function findVisibleTicket(deps: TicketsDependencies, actor: Actor, ticketId: TicketId): Ticket | undefined {
  const ticket = deps.tickets.findTicket(ticketId);
  if (ticket === undefined || !canSeeTicket(actor, ticket)) {
    return undefined;
  }
  return ticket;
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
