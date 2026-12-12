import type { Actor } from "../accounts/model.js"
import type { TicketErrorCode } from "./errors.js"
import type { Ticket } from "./model.js"
import type { TicketAction } from "./ports.js"
import { REOPEN_WINDOW_MS } from "./constants.js"

export type TransitionResult = { kind: "applied"; ticket: Ticket } | { kind: "refused"; code: Exclude<TicketErrorCode, "request_invalid" | "not_found" | "storage_unavailable"> }

export function latestDueResolutionTime(now: number): number {
  return now - REOPEN_WINDOW_MS
}

export function transitionTicket(ticket: Ticket, action: "project" | "expire", actor: Actor | null, now: number): { kind: "applied"; ticket: Ticket }
export function transitionTicket(ticket: Ticket, action: TicketAction, actor: Actor | null, now: number): TransitionResult
export function transitionTicket(ticket: Ticket, action: TicketAction | "project", actor: Actor | null, now: number): TransitionResult {
  const current = closeIfDue(ticket, now)
  if (action === "expire" || action === "project") return { kind: "applied", ticket: current }
  if (action === "comment") return current.status === "closed" ? refused("ticket_closed") : { kind: "applied", ticket: current }
  if (action === "take") return takeTicket(current, actor, now)
  if (action === "resolve") return resolveTicket(current, actor, now)
  return reopenTicket(current, actor, now)
}

function takeTicket(ticket: Ticket, actor: Actor | null, now: number): TransitionResult {
  if (!actor || actor.role !== "agent") return refused("forbidden")
  if (ticket.status === "closed") return refused("ticket_closed")
  if (ticket.status !== "open") return refused("ticket_not_open")
  return {
    kind: "applied",
    ticket: { ...ticket, status: "in_progress", assigneeId: actor.accountId, updatedAt: now, resolvedAt: null, reopenUntil: null, closedAt: null },
  }
}

function resolveTicket(ticket: Ticket, actor: Actor | null, now: number): TransitionResult {
  if (!actor || actor.role !== "agent") return refused("forbidden")
  if (ticket.status === "closed") return refused("ticket_closed")
  if (ticket.status !== "in_progress") return refused("ticket_not_in_progress")
  if (ticket.assigneeId !== actor.accountId) return refused("forbidden")
  return {
    kind: "applied",
    ticket: { ...ticket, status: "resolved", updatedAt: now, resolvedAt: now, reopenUntil: now + REOPEN_WINDOW_MS, closedAt: null },
  }
}

function reopenTicket(ticket: Ticket, actor: Actor | null, now: number): TransitionResult {
  if (!actor || actor.role !== "customer" || actor.accountId !== ticket.ownerId) return refused("forbidden")
  if (ticket.status === "closed") return refused("ticket_closed")
  if (ticket.status !== "resolved") return refused("ticket_not_resolved")
  return {
    kind: "applied",
    ticket: { ...ticket, status: "open", assigneeId: null, updatedAt: now, resolvedAt: null, reopenUntil: null, closedAt: null },
  }
}

function closeIfDue(ticket: Ticket, now: number): Ticket {
  if (ticket.status !== "resolved" || now < ticket.reopenUntil) return ticket
  return { ...ticket, status: "closed", closedAt: ticket.reopenUntil, updatedAt: ticket.reopenUntil }
}

function refused(code: Exclude<TicketErrorCode, "request_invalid" | "not_found" | "storage_unavailable">): TransitionResult {
  return { kind: "refused", code }
}
