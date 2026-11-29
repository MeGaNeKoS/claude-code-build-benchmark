import type { Actor } from "../accounts/accounts.types.js";
import type {
  InProgressTicket,
  ResolvedTicket,
  Ticket,
  TicketEvent,
  TransitionResult,
} from "./tickets.types.js";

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
  }
}

function decideTake(ticket: Ticket, actor: Actor, nowMilliseconds: number): TransitionResult {
  if (actor.role !== "agent") {
    return { ok: false, refusal: { kind: "agents_only", action: "take" } };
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
      return { ok: true, ticket: taken };
    }
    case "in_progress":
    case "resolved":
    case "closed":
      return { ok: false, refusal: { kind: "ticket_not_open", status: ticket.status } };
  }
}

function decideResolve(ticket: Ticket, actor: Actor, nowMilliseconds: number): TransitionResult {
  if (actor.role !== "agent") {
    return { ok: false, refusal: { kind: "agents_only", action: "resolve" } };
  }
  switch (ticket.status) {
    case "in_progress":
      return resolveAssignedTicket(ticket, actor, nowMilliseconds);
    case "open":
    case "resolved":
    case "closed":
      return { ok: false, refusal: { kind: "ticket_not_in_progress", status: ticket.status } };
  }
}

function resolveAssignedTicket(
  ticket: InProgressTicket,
  actor: Actor,
  nowMilliseconds: number,
): TransitionResult {
  if (ticket.assigneeId !== actor.userId) {
    return { ok: false, refusal: { kind: "not_assignee" } };
  }
  const resolved: ResolvedTicket<"resolved"> = {
    ...ticket,
    status: "resolved",
    resolvedAt: nowMilliseconds,
    updatedAt: nowMilliseconds,
  };
  return { ok: true, ticket: resolved };
}
