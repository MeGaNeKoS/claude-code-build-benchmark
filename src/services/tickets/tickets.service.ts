import type { Actor } from "../accounts/accounts.types.js";
import type { Clock } from "../../pkg/clock/clock.js";
import { canSeeTicket } from "./tickets.rules.js";
import { closeIfExpired, REOPEN_WINDOW_MILLISECONDS, transitionTicket } from "./tickets.transitions.js";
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

const CLOSE_BATCH_SIZE = 100;

export function createTicketsService(deps: TicketsDependencies): TicketsService {
  return {
    openTicket: (actor, input) => openTicket(deps, actor, input),
    listTickets: (actor, request) => listTickets(deps, actor, request),
    viewTicket: (actor, ticketId) => viewTicket(deps, actor, ticketId),
    addComment: (actor, ticketId, input) => addComment(deps, actor, ticketId, input),
    takeTicket: (actor, ticketId) => changeTicketState(deps, actor, ticketId, { kind: "take" }),
    resolveTicket: (actor, ticketId) => changeTicketState(deps, actor, ticketId, { kind: "resolve" }),
    reopenTicket: (actor, ticketId) => changeTicketState(deps, actor, ticketId, { kind: "reopen" }),
    closeExpiredTickets: () => closeExpiredTickets(deps),
  };
}

type ChangeAttempt = ChangeTicketResult | "stale";
type CommentAttempt = AddCommentResult | "stale";
type RefusedWrite = { ok: false; error: TicketRefusal };

function retryOnStale<Result>(attempt: () => Result | "stale", description: string): Result {
  const firstAttempt = attempt();
  if (firstAttempt !== "stale") {
    return firstAttempt;
  }
  const secondAttempt = attempt();
  if (secondAttempt === "stale") {
    throw new Error(`${description} found the ticket changed on both attempts`);
  }
  return secondAttempt;
}

function changeTicketState(
  deps: TicketsDependencies,
  actor: Actor,
  ticketId: TicketId,
  event: TicketEvent,
): ChangeTicketResult {
  return retryOnStale(() => attemptChange(deps, actor, ticketId, event), `${event.kind} of ticket ${ticketId}`);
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
): "stale" | RefusedWrite {
  if (deps.tickets.applyTransition(previous, closed) === "stale") {
    return "stale";
  }
  return { ok: false, error: refusal };
}

function addComment(
  deps: TicketsDependencies,
  actor: Actor,
  ticketId: TicketId,
  input: AddCommentInput,
): AddCommentResult {
  return retryOnStale(() => attemptComment(deps, actor, ticketId, input), `comment on ticket ${ticketId}`);
}

function attemptComment(
  deps: TicketsDependencies,
  actor: Actor,
  ticketId: TicketId,
  input: AddCommentInput,
): CommentAttempt {
  const ticket = findVisibleTicket(deps, actor, ticketId);
  if (ticket === undefined) {
    return { ok: false, error: { kind: "ticket_not_found" } };
  }
  const now = deps.clock.nowMilliseconds();
  const decision = transitionTicket(ticket, { kind: "comment" }, actor, now);
  switch (decision.kind) {
    case "changed":
      return writeComment(deps, ticket, actor, input, now);
    case "refused":
      return { ok: false, error: decision.refusal };
    case "refused_and_closed":
      return writeRefusedAndClosed(deps, ticket, decision.closed, decision.refusal);
  }
}

function writeComment(
  deps: TicketsDependencies,
  ticket: Ticket,
  actor: Actor,
  input: AddCommentInput,
  createdAt: number,
): CommentAttempt {
  const comment: Comment = {
    id: deps.newId(),
    ticketId: ticket.id,
    authorId: actor.userId,
    authorRole: actor.role,
    body: input.body,
    createdAt,
  };
  if (deps.tickets.insertComment(ticket, comment) === "stale") {
    return "stale";
  }
  return { ok: true, comment };
}

function viewTicket(deps: TicketsDependencies, actor: Actor, ticketId: TicketId): ViewTicketResult {
  const ticket = findVisibleTicket(deps, actor, ticketId);
  if (ticket === undefined) {
    return { ok: false, error: { kind: "ticket_not_found" } };
  }
  return { ok: true, ticket, comments: deps.tickets.listComments(ticket.id) };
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

function closeExpiredTickets(deps: TicketsDependencies): number {
  const now = deps.clock.nowMilliseconds();
  const expiredBefore = now - REOPEN_WINDOW_MILLISECONDS;
  let closedCount = 0;
  for (;;) {
    const batch = deps.tickets.listResolvedBefore(expiredBefore, CLOSE_BATCH_SIZE);
    const closedInBatch = batch.filter((ticket) => closeExpiredTicket(deps, ticket, now)).length;
    closedCount += closedInBatch;
    if (batch.length < CLOSE_BATCH_SIZE || closedInBatch === 0) {
      return closedCount;
    }
  }
}

function closeExpiredTicket(deps: TicketsDependencies, ticket: Ticket, nowMilliseconds: number): boolean {
  const closed = closeIfExpired(ticket, nowMilliseconds);
  if (closed === undefined) {
    throw new Error(`ticket ${ticket.id} was listed as resolved past its window but is not expired`);
  }
  return deps.tickets.applyTransition(ticket, closed) === "applied";
}
