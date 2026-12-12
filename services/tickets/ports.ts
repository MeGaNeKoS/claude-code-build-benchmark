import type { Actor } from "../accounts/model.js"
import type { Comment, PagePosition, Ticket, TicketId } from "./model.js"
import type { TicketErrorCode } from "./errors.js"

export type TicketClock = { now(): number }

export type CommentDraft = Omit<Comment, "createdAt">

export type CreateCommentResult =
  | { kind: "created"; comment: Comment }
  | { kind: "not_found" }
  | { kind: "ticket_closed" }

export type TicketAction = "take" | "resolve" | "reopen" | "comment" | "expire"
export type TicketMutationResult =
  | { kind: "applied"; ticket: Ticket }
  | { kind: "not_found" }
  | { kind: "refused"; code: Exclude<TicketErrorCode, "request_invalid" | "not_found" | "storage_unavailable"> }
export type ExpiryPosition = { resolvedAt: number; id: string }
export type ExpiryFailure = { ticketId: TicketId; attempts: number; cause: string }
export type ExpiryPassResult = { closed: number; failures: ExpiryFailure[] }

export type TicketRepository = {
  createTicket(ticket: Ticket): void
  findTicket(actor: Actor, ticketId: TicketId): Ticket | null
  listTickets(actor: Actor, limit: number, after: PagePosition | null): Ticket[]
  listComments(actor: Actor, ticketId: TicketId, limit: number, after: PagePosition | null): Comment[]
  createComment(actor: Actor, draft: CommentDraft, clock: TicketClock): CreateCommentResult
  applyTransition(actor: Actor | null, ticketId: TicketId, action: TicketAction, clock: TicketClock): TicketMutationResult
  findDueTickets(resolvedThrough: number, after: ExpiryPosition | null, limit: number): ExpiryPosition[]
}
