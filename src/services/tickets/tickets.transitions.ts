import type { Actor } from "../accounts/accounts.types.js";
import type {
  InProgressTicket,
  OpenTicket,
  ResolvedTicket,
  Ticket,
  TicketEvent,
  TransitionResult,
} from "./tickets.types.js";

const REOPEN_WINDOW_MILLISECONDS = 7 * 24 * 60 * 60 * 1000;

export function transitionTicket(
  ticket: Ticket,
  event: TicketEvent,
  actor: Actor,
  nowMilliseconds: number,
): TransitionResult {
  switch (event.kind) {
    case "take":
      return decideTake(ticket, actor, nowMilliseconds);
    case "resolve":
      return decideResolve(ticket, actor, nowMilliseconds);
    case "reopen":
      return decideReopen(ticket, actor, nowMilliseconds);
  }
}

function decideTake(ticket: Ticket, actor: Actor, nowMilliseconds: number): TransitionResult {
  if (actor.role !== "agent") {
    return { kind: "refused", refusal: { kind: "agents_only", action: "take" } };
  }
  switch (ticket.status) {
    case "open": {
      const taken: InProgressTicket = {
        ...ticket,
        status: "in_progress",
        assigneeId: actor.userId,
        resolvedAt: null,
        updatedAt: nowMilliseconds,
      };
      return { kind: "changed", ticket: taken };
    }
    case "in_progress":
    case "resolved":
    case "closed":
      return { kind: "refused", refusal: { kind: "ticket_not_open", status: ticket.status } };
  }
}

function decideResolve(ticket: Ticket, actor: Actor, nowMilliseconds: number): TransitionResult {
  if (actor.role !== "agent") {
    return { kind: "refused", refusal: { kind: "agents_only", action: "resolve" } };
  }
  switch (ticket.status) {
    case "in_progress":
      return resolveAssignedTicket(ticket, actor, nowMilliseconds);
    case "open":
    case "resolved":
    case "closed":
      return { kind: "refused", refusal: { kind: "ticket_not_in_progress", status: ticket.status } };
  }
}

function resolveAssignedTicket(
  ticket: InProgressTicket,
  actor: Actor,
  nowMilliseconds: number,
): TransitionResult {
  if (ticket.assigneeId !== actor.userId) {
    return { kind: "refused", refusal: { kind: "not_assignee" } };
  }
  const resolved: ResolvedTicket<"resolved"> = {
    ...ticket,
    status: "resolved",
    resolvedAt: nowMilliseconds,
    updatedAt: nowMilliseconds,
  };
  return { kind: "changed", ticket: resolved };
}

function decideReopen(ticket: Ticket, actor: Actor, nowMilliseconds: number): TransitionResult {
  if (actor.role !== "customer") {
    return { kind: "refused", refusal: { kind: "customers_only", action: "reopen" } };
  }
  switch (ticket.status) {
    case "open":
    case "in_progress":
      return { kind: "refused", refusal: { kind: "ticket_not_resolved", status: ticket.status } };
    case "closed":
      return { kind: "refused", refusal: { kind: "ticket_closed" } };
    case "resolved":
      return reopenResolvedTicket(ticket, nowMilliseconds);
  }
}

function reopenResolvedTicket(
  ticket: ResolvedTicket<"resolved">,
  nowMilliseconds: number,
): TransitionResult {
  const windowEndedAt = ticket.resolvedAt + REOPEN_WINDOW_MILLISECONDS;
  if (nowMilliseconds >= windowEndedAt) {
    const closed: ResolvedTicket<"closed"> = { ...ticket, status: "closed", updatedAt: nowMilliseconds };
    return {
      kind: "refused_and_closed",
      refusal: { kind: "reopen_window_passed", windowEndedAt },
      closed,
    };
  }
  const reopened: OpenTicket = {
    ...ticket,
    status: "open",
    assigneeId: null,
    resolvedAt: null,
    updatedAt: nowMilliseconds,
  };
  return { kind: "changed", ticket: reopened };
}
