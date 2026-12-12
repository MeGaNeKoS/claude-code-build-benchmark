import { DatabaseSync } from "node:sqlite"
import type { Actor } from "../../services/accounts/model.js"
import { canComment } from "../../services/tickets/service.js"
import { createComment as makeComment, restoreTicket, type Comment, type PagePosition, type Ticket, type TicketId } from "../../services/tickets/model.js"
import type { CommentDraft, CreateCommentResult, TicketClock, TicketRepository } from "../../services/tickets/ports.js"

export function createTicketsRepository(database: DatabaseSync): TicketRepository {
  function createTicket(ticket: Ticket): void {
    database.prepare("INSERT INTO tickets(id, title, description, status, owner_id, assignee_id, created_at, updated_at, resolved_at, reopen_until, closed_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)")
      .run(ticket.id, ticket.title, ticket.description, ticket.status, ticket.ownerId, ticket.assigneeId, ticket.createdAt, ticket.updatedAt, ticket.resolvedAt, ticket.reopenUntil, ticket.closedAt)
  }

  function findTicket(actor: Actor, ticketId: TicketId): Ticket | null {
    const row = database.prepare("SELECT id, title, description, status, owner_id, assignee_id, created_at, updated_at, resolved_at, reopen_until, closed_at FROM tickets WHERE id = ? AND (? = 'agent' OR owner_id = ?)")
      .get(ticketId, actor.role, actor.accountId)
    return row === undefined ? null : decodeTicket(row)
  }

  function listTickets(actor: Actor, limit: number, after: PagePosition | null): Ticket[] {
    const rows = after
      ? database.prepare("SELECT id, title, description, status, owner_id, assignee_id, created_at, updated_at, resolved_at, reopen_until, closed_at FROM tickets WHERE (? = 'agent' OR owner_id = ?) AND (created_at < ? OR (created_at = ? AND id < ?)) ORDER BY created_at DESC, id DESC LIMIT ?")
        .all(actor.role, actor.accountId, after.createdAt, after.createdAt, after.id, limit)
      : database.prepare("SELECT id, title, description, status, owner_id, assignee_id, created_at, updated_at, resolved_at, reopen_until, closed_at FROM tickets WHERE (? = 'agent' OR owner_id = ?) ORDER BY created_at DESC, id DESC LIMIT ?")
        .all(actor.role, actor.accountId, limit)
    return rows.map(decodeTicket)
  }

  function listComments(actor: Actor, ticketId: TicketId, limit: number, after: PagePosition | null): Comment[] {
    const rows = after
      ? database.prepare("SELECT comments.id, comments.ticket_id, comments.author_id, comments.body, comments.created_at FROM comments JOIN tickets ON tickets.id = comments.ticket_id WHERE comments.ticket_id = ? AND (? = 'agent' OR tickets.owner_id = ?) AND (comments.created_at > ? OR (comments.created_at = ? AND comments.id > ?)) ORDER BY comments.created_at ASC, comments.id ASC LIMIT ?")
        .all(ticketId, actor.role, actor.accountId, after.createdAt, after.createdAt, after.id, limit)
      : database.prepare("SELECT comments.id, comments.ticket_id, comments.author_id, comments.body, comments.created_at FROM comments JOIN tickets ON tickets.id = comments.ticket_id WHERE comments.ticket_id = ? AND (? = 'agent' OR tickets.owner_id = ?) ORDER BY comments.created_at ASC, comments.id ASC LIMIT ?")
        .all(ticketId, actor.role, actor.accountId, limit)
    return rows.map(decodeComment)
  }

  function createComment(actor: Actor, draft: CommentDraft, clock: TicketClock): CreateCommentResult {
    database.exec("BEGIN IMMEDIATE")
    try {
      const row = database.prepare("SELECT id, title, description, status, owner_id, assignee_id, created_at, updated_at, resolved_at, reopen_until, closed_at FROM tickets WHERE id = ? AND (? = 'agent' OR owner_id = ?)")
        .get(draft.ticketId, actor.role, actor.accountId)
      if (row === undefined) {
        database.exec("ROLLBACK")
        return { kind: "not_found" }
      }
      const ticket = decodeTicket(row)
      const now = clock.now()
      if (!canComment(ticket, now)) {
        database.exec("ROLLBACK")
        return { kind: "ticket_closed" }
      }
      const comment = makeComment({ ...draft, createdAt: now })
      database.prepare("INSERT INTO comments(id, ticket_id, author_id, body, created_at) VALUES (?, ?, ?, ?, ?)")
        .run(comment.id, comment.ticketId, comment.authorId, comment.body, comment.createdAt)
      database.exec("COMMIT")
      return { kind: "created", comment }
    } catch (error) {
      database.exec("ROLLBACK")
      throw error
    }
  }

  return { createTicket, findTicket, listTickets, listComments, createComment }
}

function decodeTicket(row: unknown): Ticket {
  return restoreTicket({
    id: readString(row, "id"),
    title: readString(row, "title"),
    description: readString(row, "description"),
    status: readString(row, "status"),
    ownerId: readString(row, "owner_id"),
    assigneeId: readNullableString(row, "assignee_id"),
    createdAt: readNumber(row, "created_at"),
    updatedAt: readNumber(row, "updated_at"),
    resolvedAt: readNullableNumber(row, "resolved_at"),
    reopenUntil: readNullableNumber(row, "reopen_until"),
    closedAt: readNullableNumber(row, "closed_at"),
  })
}

function decodeComment(row: unknown): Comment {
  return makeComment({
    id: readString(row, "id"),
    ticketId: readString(row, "ticket_id"),
    authorId: readString(row, "author_id"),
    body: readString(row, "body"),
    createdAt: readNumber(row, "created_at"),
  })
}

function readString(row: unknown, key: string): string {
  const value = readField(row, key)
  if (typeof value !== "string") throw new Error(`stored ${key} is invalid`)
  return value
}

function readNullableString(row: unknown, key: string): string | null {
  const value = readField(row, key)
  if (value !== null && typeof value !== "string") throw new Error(`stored ${key} is invalid`)
  return value
}

function readNumber(row: unknown, key: string): number {
  const value = readField(row, key)
  if (typeof value !== "number" || !Number.isSafeInteger(value)) throw new Error(`stored ${key} is invalid`)
  return value
}

function readNullableNumber(row: unknown, key: string): number | null {
  const value = readField(row, key)
  if (value !== null && (typeof value !== "number" || !Number.isSafeInteger(value))) throw new Error(`stored ${key} is invalid`)
  return value
}

function readField(row: unknown, key: string): unknown {
  if (typeof row !== "object" || row === null) throw new Error("stored row is invalid")
  return Reflect.get(row, key)
}
