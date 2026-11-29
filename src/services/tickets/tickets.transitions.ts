import type { Actor } from "../accounts/accounts.types.js";
import type { InProgressTicket, Ticket, TicketEvent, TransitionResult } from "./tickets.types.js";

export function transitionTicket(
  ticket: Ticket,
  event: TicketEvent,
  actor: Actor,
  nowMilliseconds: number,
): TransitionResult {
  switch (event.kind) {
    case "take":
      return decideTake(ticket, actor, nowMilliseconds);
  }
}

function decideTake(ticket: Ticket, actor: Actor, nowMilliseconds: number): TransitionResult {
  if (actor.role !== "agent") {
    return { ok: false, refusal: { kind: "agents_only" } };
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
