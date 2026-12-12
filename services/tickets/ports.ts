import type { Actor } from "../accounts/model.js"
import type { Comment, PagePosition, Ticket, TicketId } from "./model.js"

export type TicketClock = { now(): number }

export type CommentDraft = Omit<Comment, "createdAt">

export type CreateCommentResult =
  | { kind: "created"; comment: Comment }
  | { kind: "not_found" }
  | { kind: "ticket_closed" }

export type TicketRepository = {
  createTicket(ticket: Ticket): void
  findTicket(actor: Actor, ticketId: TicketId): Ticket | null
  listTickets(actor: Actor, limit: number, after: PagePosition | null): Ticket[]
  listComments(actor: Actor, ticketId: TicketId, limit: number, after: PagePosition | null): Comment[]
  createComment(actor: Actor, draft: CommentDraft, clock: TicketClock): CreateCommentResult
}
