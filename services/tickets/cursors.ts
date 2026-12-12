import { TicketError } from "./errors.js"
import type { Actor } from "../accounts/model.js"
import { parseTicketId, type PagePosition } from "./model.js"

const DEFAULT_PAGE_SIZE = 25
const MAX_PAGE_SIZE = 100

export function parsePageSize(value: string | null): number {
  if (value === null) return DEFAULT_PAGE_SIZE
  if (!/^[1-9][0-9]*$/.test(value)) throw new TicketError("request_invalid", "limit is invalid")
  const limit = Number(value)
  if (!Number.isSafeInteger(limit) || limit > MAX_PAGE_SIZE) throw new TicketError("request_invalid", "limit is invalid")
  return limit
}

export function parseCursor(value: string | null, scope: string): PagePosition | null {
  if (value === null) return null
  if (!/^[A-Za-z0-9_-]+$/.test(value)) throw new TicketError("request_invalid", "cursor is invalid")
  const bytes = Buffer.from(value, "base64url")
  if (bytes.toString("base64url") !== value) throw new TicketError("request_invalid", "cursor is invalid")
  let parsed: unknown
  try {
    parsed = JSON.parse(new TextDecoder("utf-8", { fatal: true }).decode(bytes)) as unknown
  } catch {
    throw new TicketError("request_invalid", "cursor is invalid")
  }
  if (typeof parsed !== "object" || parsed === null || Array.isArray(parsed)) throw new TicketError("request_invalid", "cursor is invalid")
  if (Reflect.ownKeys(parsed).length !== 4) throw new TicketError("request_invalid", "cursor is invalid")
  const version = Reflect.get(parsed, "version")
  const storedScope = Reflect.get(parsed, "scope")
  const createdAt = Reflect.get(parsed, "createdAt")
  const id = Reflect.get(parsed, "id")
  if (version !== 1 || storedScope !== scope || typeof createdAt !== "number" || !Number.isSafeInteger(createdAt) || createdAt < 0) throw new TicketError("request_invalid", "cursor is invalid")
  return { createdAt, id: parseTicketId(id) }
}

export function createCursor(position: PagePosition, scope: string): string {
  return Buffer.from(JSON.stringify({ version: 1, scope, createdAt: position.createdAt, id: position.id })).toString("base64url")
}

export function ticketCursorScope(actor: Actor): string {
  return `tickets:${actor.role}:${actor.accountId}`
}

export function commentCursorScope(actor: Actor, ticketId: string): string {
  return `comments:${ticketId}:${actor.role}:${actor.accountId}`
}
