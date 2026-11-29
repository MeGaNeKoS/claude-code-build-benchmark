import type { Actor } from "../accounts/accounts.types.js";
import type {
  InProgressTicket,
  OpenTicket,
  ResolvedTicket,
  Ticket,
  TicketEvent,
  TicketRefusal,
  TransitionResult,
} from "./tickets.types.js";

export const REOPEN_WINDOW_MILLISECONDS = 7 * 24 * 60 * 60 * 1000;

export function transitionTicket(
  ticket: Ticket,
  event: TicketEvent,
  actor: Actor,
  nowMilliseconds: number,
): TransitionResult {
  const roleRefusal = refusalForRole(event, actor);
  if (roleRefusal !== undefined) {
    return { kind: "refused", refusal: roleRefusal };
  }
  if (ticket.status === "closed") {
    return { kind: "refused", refusal: { kind: "ticket_closed" } };
  }
  if (ticket.status === "resolved" && isWindowPassed(ticket, nowMilliseconds)) {
    return {
      kind: "refused_and_closed",
      refusal: windowPassedRefusal(event, ticket),
      closed: closeResolved(ticket, nowMilliseconds),
    };
  }
  switch (event.kind) {
    case "take":
      return decideTake(ticket, actor, nowMilliseconds);
    case "resolve":
      return decideResolve(ticket, actor, nowMilliseconds);
    case "reopen":
      return decideReopen(ticket, nowMilliseconds);
    case "comment":
      return decideComment(ticket, nowMilliseconds);
  }
}

export function closeIfExpired(ticket: Ticket, nowMilliseconds: number): ResolvedTicket<"closed"> | undefined {
  if (ticket.status !== "resolved" || !isWindowPassed(ticket, nowMilliseconds)) {
    return undefined;
  }
  return closeResolved(ticket, nowMilliseconds);
}

function refusalForRole(event: TicketEvent, actor: Actor): TicketRefusal | undefined {
  switch (event.kind) {
    case "take":
      return actor.role === "agent" ? undefined : { kind: "agents_only", action: "take" };
    case "resolve":
      return actor.role === "agent" ? undefined : { kind: "agents_only", action: "resolve" };
    case "reopen":
      return actor.role === "customer" ? undefined : { kind: "customers_only", action: "reopen" };
    case "comment":
      return undefined;
  }
}

function windowEndsAt(ticket: ResolvedTicket<"resolved">): number {
  return ticket.resolvedAt + REOPEN_WINDOW_MILLISECONDS;
}

function isWindowPassed(ticket: ResolvedTicket<"resolved">, nowMilliseconds: number): boolean {
  return nowMilliseconds >= windowEndsAt(ticket);
}

function closeResolved(ticket: ResolvedTicket<"resolved">, nowMilliseconds: number): ResolvedTicket<"closed"> {
  return { ...ticket, status: "closed", updatedAt: nowMilliseconds };
}

function windowPassedRefusal(event: TicketEvent, ticket: ResolvedTicket<"resolved">): TicketRefusal {
  switch (event.kind) {
    case "reopen":
      return { kind: "reopen_window_passed", windowEndedAt: windowEndsAt(ticket) };
    case "take":
    case "resolve":
    case "comment":
      return { kind: "ticket_closed" };
  }
}

function decideTake(ticket: Ticket, actor: Actor, nowMilliseconds: number): TransitionResult {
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
      return { kind: "refused", refusal: { kind: "ticket_not_open", status: ticket.status } };
    case "closed":
      return { kind: "refused", refusal: { kind: "ticket_closed" } };
  }
}

function decideResolve(ticket: Ticket, actor: Actor, nowMilliseconds: number): TransitionResult {
  switch (ticket.status) {
    case "in_progress":
      return resolveAssignedTicket(ticket, actor, nowMilliseconds);
    case "open":
    case "resolved":
      return { kind: "refused", refusal: { kind: "ticket_not_in_progress", status: ticket.status } };
    case "closed":
      return { kind: "refused", refusal: { kind: "ticket_closed" } };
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

function decideReopen(ticket: Ticket, nowMilliseconds: number): TransitionResult {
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

function reopenResolvedTicket(ticket: ResolvedTicket<"resolved">, nowMilliseconds: number): TransitionResult {
  const reopened: OpenTicket = {
    ...ticket,
    status: "open",
    assigneeId: null,
    resolvedAt: null,
    updatedAt: nowMilliseconds,
  };
  return { kind: "changed", ticket: reopened };
}

function decideComment(ticket: Ticket, nowMilliseconds: number): TransitionResult {
  switch (ticket.status) {
    case "open":
    case "in_progress":
    case "resolved":
      return { kind: "changed", ticket: { ...ticket, updatedAt: nowMilliseconds } };
    case "closed":
      return { kind: "refused", refusal: { kind: "ticket_closed" } };
  }
}
