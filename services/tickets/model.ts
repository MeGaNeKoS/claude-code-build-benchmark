import type { AccountId } from "../accounts/model.js"
import { TicketError } from "./errors.js"
import { REOPEN_WINDOW_MS } from "./constants.js"

export type TicketId = string
export type TicketStatus = "open" | "in_progress" | "resolved" | "closed"

type TicketFields = {
  id: TicketId
  title: string
  description: string
  ownerId: AccountId
  createdAt: number
  updatedAt: number
}

export type Ticket =
  | (TicketFields & { status: "open"; assigneeId: null; resolvedAt: null; reopenUntil: null; closedAt: null })
  | (TicketFields & { status: "in_progress"; assigneeId: AccountId; resolvedAt: null; reopenUntil: null; closedAt: null })
  | (TicketFields & { status: "resolved"; assigneeId: AccountId; resolvedAt: number; reopenUntil: number; closedAt: null })
  | (TicketFields & { status: "closed"; assigneeId: AccountId; resolvedAt: number; reopenUntil: number; closedAt: number })

export type CommentId = string

export type Comment = {
  id: CommentId
  ticketId: TicketId
  authorId: AccountId
  body: string
  createdAt: number
}

export type PagePosition = { createdAt: number; id: string }

export function parseTicketId(value: unknown): TicketId {
  if (typeof value !== "string" || !isUuid(value)) throw new TicketError("request_invalid", "ticket id is invalid")
  return value.toLowerCase()
}

export function parseTicketText(value: unknown, field: "title" | "description" | "body"): string {
  const maximum = field === "title" ? 160 : field === "description" ? 4000 : 2000
  if (typeof value !== "string") throw new TicketError("request_invalid", `${field} is invalid`, field)
  const text = value.trim()
  if (!text || [...text].length > maximum || hasInvalidUnicode(text)) throw new TicketError("request_invalid", `${field} is invalid`, field)
  return text
}

export function createOpenTicket(fields: Omit<TicketFields, "updatedAt">): Ticket {
  return {
    ...fields,
    updatedAt: fields.createdAt,
    status: "open",
    assigneeId: null,
    resolvedAt: null,
    reopenUntil: null,
    closedAt: null,
  }
}

export function restoreTicket(fields: {
  id: string
  title: string
  description: string
  status: string
  ownerId: string
  assigneeId: string | null
  createdAt: number
  updatedAt: number
  resolvedAt: number | null
  reopenUntil: number | null
  closedAt: number | null
}): Ticket {
  const common = {
    id: parseTicketId(fields.id),
    title: requireStoredText(fields.title, "title"),
    description: requireStoredText(fields.description, "description"),
    ownerId: requireStoredUuid(fields.ownerId, "owner id"),
    createdAt: requireTimestamp(fields.createdAt),
    updatedAt: requireTimestamp(fields.updatedAt),
  }
  if (common.updatedAt < common.createdAt) throw new Error("stored ticket timestamps are invalid")

  if (fields.status === "open" && fields.assigneeId === null && fields.resolvedAt === null && fields.reopenUntil === null && fields.closedAt === null) {
    return { ...common, status: "open", assigneeId: null, resolvedAt: null, reopenUntil: null, closedAt: null }
  }
  if (fields.status === "in_progress" && fields.assigneeId !== null && fields.resolvedAt === null && fields.reopenUntil === null && fields.closedAt === null) {
    return { ...common, status: "in_progress", assigneeId: requireStoredUuid(fields.assigneeId, "assignee id"), resolvedAt: null, reopenUntil: null, closedAt: null }
  }
  if (fields.status === "resolved" && fields.assigneeId !== null && fields.resolvedAt !== null && fields.reopenUntil !== null && fields.closedAt === null) {
    const resolvedAt = requireTimestamp(fields.resolvedAt)
    const reopenUntil = requireTimestamp(fields.reopenUntil)
    if (reopenUntil !== resolvedAt + REOPEN_WINDOW_MS) throw new Error("stored ticket deadline is invalid")
    return { ...common, status: "resolved", assigneeId: requireStoredUuid(fields.assigneeId, "assignee id"), resolvedAt, reopenUntil, closedAt: null }
  }
  if (fields.status === "closed" && fields.assigneeId !== null && fields.resolvedAt !== null && fields.reopenUntil !== null && fields.closedAt !== null) {
    const resolvedAt = requireTimestamp(fields.resolvedAt)
    const reopenUntil = requireTimestamp(fields.reopenUntil)
    const closedAt = requireTimestamp(fields.closedAt)
    if (reopenUntil !== resolvedAt + REOPEN_WINDOW_MS || closedAt !== reopenUntil || common.updatedAt !== reopenUntil) throw new Error("stored closed ticket is invalid")
    return { ...common, status: "closed", assigneeId: requireStoredUuid(fields.assigneeId, "assignee id"), resolvedAt, reopenUntil, closedAt }
  }
  throw new Error("stored ticket state is invalid")
}

export function createComment(fields: Comment): Comment {
  const body = parseTicketText(fields.body, "body")
  if (body !== fields.body) throw new Error("stored comment body is not canonical")
  return {
    id: parseCommentId(fields.id),
    ticketId: parseTicketId(fields.ticketId),
    authorId: requireStoredUuid(fields.authorId, "comment author id"),
    body,
    createdAt: requireTimestamp(fields.createdAt),
  }
}

export function parseCommentId(value: unknown): CommentId {
  if (typeof value !== "string" || !isUuid(value)) throw new TicketError("request_invalid", "comment id is invalid")
  return value.toLowerCase()
}

function requireStoredText(value: string, field: "title" | "description"): string {
  const parsed = parseTicketText(value, field)
  if (parsed !== value) throw new Error(`stored ${field} is not canonical`)
  return parsed
}

function requireStoredUuid(value: string, field: string): string {
  if (!isUuid(value)) throw new Error(`stored ${field} is invalid`)
  return value.toLowerCase()
}

function requireTimestamp(value: number): number {
  if (!Number.isSafeInteger(value) || value < 0) throw new Error("stored timestamp is invalid")
  return value
}

function isUuid(value: string): boolean {
  return /^[0-9a-f]{8}-[0-9a-f]{4}-[1-8][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i.test(value)
}

function hasInvalidUnicode(value: string): boolean {
  return /[\uD800-\uDBFF](?![\uDC00-\uDFFF])|(?<![\uD800-\uDBFF])[\uDC00-\uDFFF]/u.test(value)
}
