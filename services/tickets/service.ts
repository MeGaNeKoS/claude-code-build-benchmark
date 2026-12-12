import type { Actor } from "../accounts/model.js"
import { TicketError } from "./errors.js"
import { commentCursorScope, createCursor, parseCursor, parsePageSize, ticketCursorScope } from "./cursors.js"
import { createOpenTicket, parseTicketId, parseTicketText, type Comment, type Ticket } from "./model.js"
import type { ExpiryPassResult, ExpiryPosition, TicketAction, TicketClock, TicketRepository } from "./ports.js"
import { latestDueResolutionTime, transitionTicket } from "./transitions.js"

export type TicketPage = { items: Ticket[]; nextCursor: string | null }
export type CommentPage = { items: Comment[]; nextCursor: string | null }

export function createTicketService(dependencies: { repository: TicketRepository; clock: TicketClock; ids: { next(): string } }) {
  const { repository, clock, ids } = dependencies

  function createTicket(actor: Actor, titleValue: unknown, descriptionValue: unknown): Ticket {
    if (actor.role !== "customer") throw new TicketError("forbidden", "agents cannot open customer tickets")
    const ticket = createOpenTicket({
      id: ids.next(),
      title: parseTicketText(titleValue, "title"),
      description: parseTicketText(descriptionValue, "description"),
      ownerId: actor.accountId,
      createdAt: clock.now(),
    })
    repository.createTicket(ticket)
    return ticket
  }

  function listTickets(actor: Actor, limitValue: string | null, cursorValue: string | null): TicketPage {
    const limit = parsePageSize(limitValue)
    const scope = ticketCursorScope(actor)
    const after = parseCursor(cursorValue, scope)
    const fetched = repository.listTickets(actor, limit + 1, after).map(projectTicket)
    const items = fetched.slice(0, limit)
    const last = items.at(-1)
    const nextCursor = fetched.length > limit && last ? createCursor({ createdAt: last.createdAt, id: last.id }, scope) : null
    return { items, nextCursor }
  }

  function getTicket(actor: Actor, ticketIdValue: unknown): Ticket {
    const ticketId = parseTicketId(ticketIdValue)
    const ticket = repository.findTicket(actor, ticketId)
    if (!ticket) throw new TicketError("not_found", "ticket was not found")
    return projectTicket(ticket)
  }

  function listComments(actor: Actor, ticketIdValue: unknown, limitValue: string | null, cursorValue: string | null): CommentPage {
    const ticketId = parseTicketId(ticketIdValue)
    const ticket = repository.findTicket(actor, ticketId)
    if (!ticket) throw new TicketError("not_found", "ticket was not found")
    projectTicket(ticket)
    const limit = parsePageSize(limitValue)
    const scope = commentCursorScope(actor, ticketId)
    const after = parseCursor(cursorValue, scope)
    const fetched = repository.listComments(actor, ticketId, limit + 1, after)
    const items = fetched.slice(0, limit)
    const last = items.at(-1)
    const nextCursor = fetched.length > limit && last ? createCursor({ createdAt: last.createdAt, id: last.id }, scope) : null
    return { items, nextCursor }
  }

  function createComment(actor: Actor, ticketIdValue: unknown, bodyValue: unknown): Comment {
    const ticketId = parseTicketId(ticketIdValue)
    const draft = {
      id: ids.next(),
      ticketId,
      authorId: actor.accountId,
      body: parseTicketText(bodyValue, "body"),
    }
    const result = repository.createComment(actor, draft, clock)
    if (result.kind === "not_found") throw new TicketError("not_found", "ticket was not found")
    if (result.kind === "ticket_closed") throw new TicketError("ticket_closed", "ticket does not accept comments")
    return result.comment
  }

  function take(actor: Actor, ticketIdValue: unknown): Ticket {
    return applyLifecycleAction(actor, ticketIdValue, "take")
  }

  function resolve(actor: Actor, ticketIdValue: unknown): Ticket {
    return applyLifecycleAction(actor, ticketIdValue, "resolve")
  }

  function reopen(actor: Actor, ticketIdValue: unknown): Ticket {
    return applyLifecycleAction(actor, ticketIdValue, "reopen")
  }

  function expireDue(): ExpiryPassResult {
    const MAX_CLOSURES_PER_PASS = 100
    const MAX_ATTEMPTS_PER_TICKET = 3
    const failures: ExpiryPassResult["failures"] = []
    let closed = 0
    let scanned = 0
    let after: ExpiryPosition | null = null
    while (scanned < MAX_CLOSURES_PER_PASS) {
      const due = repository.findDueTickets(latestDueResolutionTime(clock.now()), after, MAX_CLOSURES_PER_PASS - scanned)
      if (due.length === 0) break
      scanned += due.length
      for (const position of due) {
        after = position
        const failure = closeDueTicket(position.id, MAX_ATTEMPTS_PER_TICKET)
        if (failure) failures.push(failure)
        else closed += 1
      }
      if (due.length < MAX_CLOSURES_PER_PASS - (scanned - due.length)) break
    }
    return { closed, failures }
  }

  function applyLifecycleAction(actor: Actor, ticketIdValue: unknown, action: TicketAction): Ticket {
    const ticketId = parseTicketId(ticketIdValue)
    const result = repository.applyTransition(actor, ticketId, action, clock)
    if (result.kind === "not_found") throw new TicketError("not_found", "ticket was not found")
    if (result.kind === "refused") throw new TicketError(result.code, lifecycleDetail(result.code))
    return result.ticket
  }

  function projectTicket(ticket: Ticket): Ticket {
    const result = transitionTicket(ticket, "project", null, clock.now())
    return result.ticket
  }

  function closeDueTicket(ticketId: string, maximumAttempts: number): ExpiryPassResult["failures"][number] | null {
    for (let attempt = 1; attempt <= maximumAttempts; attempt += 1) {
      try {
        const result = repository.applyTransition(null, parseTicketId(ticketId), "expire", clock)
        if (result.kind === "refused") return { ticketId, attempts: attempt, cause: result.code }
        return result.kind === "applied" && result.ticket.status === "closed" ? null : null
      } catch (error) {
        if (attempt === maximumAttempts) return { ticketId, attempts: maximumAttempts, cause: error instanceof TicketError ? error.code : error instanceof Error ? error.name : "unknown" }
      }
    }
    return { ticketId, attempts: maximumAttempts, cause: "unknown" }
  }

  return { createTicket, listTickets, getTicket, listComments, createComment, take, resolve, reopen, expireDue }
}

function lifecycleDetail(code: string): string {
  if (code === "forbidden") return "actor cannot perform this ticket action"
  if (code === "ticket_not_open") return "ticket is not open"
  if (code === "ticket_not_in_progress") return "ticket is not in progress"
  if (code === "ticket_not_resolved") return "ticket is not resolved"
  if (code === "ticket_closed") return "ticket is closed"
  return "ticket action could not be completed"
}

