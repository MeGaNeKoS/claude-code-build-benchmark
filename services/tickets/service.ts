import type { Actor } from "../accounts/model.js"
import { TicketError } from "./errors.js"
import { commentCursorScope, createCursor, parseCursor, parsePageSize, ticketCursorScope } from "./cursors.js"
import { createOpenTicket, parseTicketId, parseTicketText, type Comment, type Ticket } from "./model.js"
import type { TicketClock, TicketRepository } from "./ports.js"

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
    const fetched = repository.listTickets(actor, limit + 1, after)
    const items = fetched.slice(0, limit)
    const last = items.at(-1)
    const nextCursor = fetched.length > limit && last ? createCursor({ createdAt: last.createdAt, id: last.id }, scope) : null
    return { items, nextCursor }
  }

  function getTicket(actor: Actor, ticketIdValue: unknown): Ticket {
    const ticketId = parseTicketId(ticketIdValue)
    const ticket = repository.findTicket(actor, ticketId)
    if (!ticket) throw new TicketError("not_found", "ticket was not found")
    return ticket
  }

  function listComments(actor: Actor, ticketIdValue: unknown, limitValue: string | null, cursorValue: string | null): CommentPage {
    const ticketId = parseTicketId(ticketIdValue)
    if (!repository.findTicket(actor, ticketId)) throw new TicketError("not_found", "ticket was not found")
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

  return { createTicket, listTickets, getTicket, listComments, createComment }
}

export function canComment(ticket: Ticket, now: number): boolean {
  return ticket.status === "open" || ticket.status === "in_progress" || (ticket.status === "resolved" && now < ticket.reopenUntil)
}

