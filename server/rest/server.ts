import { randomUUID } from "node:crypto"
import { createServer, type IncomingMessage, type Server, type ServerResponse } from "node:http"
import { isIP } from "node:net"
import type { AccountService } from "../../services/accounts/service.js"
import { AccountError } from "../../services/accounts/errors.js"
import { createTicketService, type TicketPage, type CommentPage } from "../../services/tickets/service.js"
import { TicketError } from "../../services/tickets/errors.js"
import type { Ticket, Comment } from "../../services/tickets/model.js"
import type { Logger } from "../../pkg/logging/logger.js"
import { HttpProblem, writeProblem } from "./problems.js"

const HEADER_TIMEOUT_MS = 5000
const REQUEST_TIMEOUT_MS = 15000
const KEEP_ALIVE_TIMEOUT_MS = 5000
const SOCKET_TIMEOUT_MS = 15000
const JSON_BODY_LIMIT_BYTES = 32768

export function createRestServer(logger: Logger, accounts: AccountService, tickets: TicketService): Server {
  const server = createServer({ maxHeaderSize: 8192 }, (request, response) => void dispatchRequest(request, response, logger, accounts, tickets))
  server.headersTimeout = HEADER_TIMEOUT_MS
  server.requestTimeout = REQUEST_TIMEOUT_MS
  server.keepAliveTimeout = KEEP_ALIVE_TIMEOUT_MS
  server.timeout = SOCKET_TIMEOUT_MS
  return server
}

async function dispatchRequest(request: IncomingMessage, response: ServerResponse, logger: Logger, accounts: AccountService, tickets: TicketService): Promise<void> {
  const requestId = randomUUID()
  const startedAt = Date.now()
  const requestedPath = request.url?.split("?", 1)[0] ?? ""
  const route = routeTemplate(requestedPath)
  response.setHeader("Cache-Control", "no-store")
  response.setHeader("X-Request-Id", requestId)
  const finish = (status: number): void => logger.info("http_request", { request_id: requestId, method: request.method ?? "", route, status, duration_ms: Date.now() - startedAt })

  try {
    if (requestedPath === "/health/live" || requestedPath === "/health/ready") {
      if (request.method !== "GET") throw new HttpProblem(405, "method_not_allowed", "Method not allowed", "method is not allowed")
      writeJson(response, 200, { status: requestedPath.endsWith("live") ? "live" : "ready" })
      finish(200)
      return
    }
    if (requestedPath === "/v1/accounts" || requestedPath === "/v1/sessions") {
      if (request.method !== "POST") throw new HttpProblem(405, "method_not_allowed", "Method not allowed", "method is not allowed")
      const ipAddress = trustedProxyIp(request)
      const body = await readJsonBody(request)
      const credentials = readCredentials(body)
      if (requestedPath === "/v1/accounts") {
        await accounts.signup(credentials.email, credentials.password, ipAddress)
        writeJson(response, 200, { accepted: true })
      } else {
        const session = await accounts.signIn(credentials.email, credentials.password, ipAddress)
        writeJson(response, 201, { accessToken: session.accessToken, tokenType: "Bearer", expiresAt: new Date(session.expiresAt).toISOString() })
      }
      finish(response.statusCode)
      return
    }
    if (requestedPath === "/v1/sessions/current") {
      if (request.method !== "DELETE") throw new HttpProblem(405, "method_not_allowed", "Method not allowed", "method is not allowed")
      accounts.signOut(bearerToken(request))
      response.statusCode = 204
      response.end()
      finish(204)
      return
    }
    const ticketResponse = await dispatchTicketRequest(request, response, requestedPath, accounts, tickets)
    if (ticketResponse !== null) {
      finish(ticketResponse)
      return
    }
    throw new HttpProblem(404, "not_found", "Not found", "route was not found")
  } catch (error) {
    const problem = mapProblem(error)
    if (problem.status === 500) logger.error("http_internal_error", { request_id: requestId, cause: error instanceof Error ? error.name : "unknown" })
    writeProblem(response, problem, requestId, problem.status === 405 ? allowedMethods(requestedPath) : undefined)
    finish(problem.status)
  }
}

function allowedMethods(path: string): string {
  if (path === "/v1/accounts" || path === "/v1/sessions") return "POST"
  if (path === "/v1/sessions/current") return "DELETE"
  if (path === "/v1/tickets" || /^\/v1\/tickets\/[^/]+\/comments$/.test(path)) return "GET, POST"
  if (/^\/v1\/tickets\/[^/]+\/(take|resolve|reopen)$/.test(path)) return "POST"
  return "GET"
}

function routeTemplate(path: string): string {
  if (["/health/live", "/health/ready", "/v1/accounts", "/v1/sessions", "/v1/sessions/current"].includes(path)) return path
  if (path === "/v1/tickets") return path
  if (/^\/v1\/tickets\/[^/]+\/comments$/.test(path)) return "/v1/tickets/{id}/comments"
  if (/^\/v1\/tickets\/[^/]+\/(take|resolve|reopen)$/.test(path)) return "/v1/tickets/{id}/{action}"
  if (/^\/v1\/tickets\/[^/]+$/.test(path)) return "/v1/tickets/{id}"
  return "unknown"
}

function mapProblem(error: unknown): HttpProblem {
  if (error instanceof HttpProblem) return error
  if (error instanceof AccountError) {
    if (error.code === "request_invalid") return new HttpProblem(400, error.code, "Request invalid", error.message)
    if (error.code === "invalid_credentials" || error.code === "authorization_required") return new HttpProblem(401, error.code, "Unauthorized", error.message)
    if (error.code === "rate_limited") return new HttpProblem(429, error.code, "Too many requests", error.message)
  }
  if (error instanceof TicketError) {
    if (error.code === "request_invalid") return new HttpProblem(400, error.code, "Request invalid", error.message, error.field ? [{ field: error.field, message: error.message }] : [])
    if (error.code === "forbidden") return new HttpProblem(403, error.code, "Forbidden", error.message)
    if (error.code === "not_found") return new HttpProblem(404, error.code, "Not found", error.message)
    if (error.code === "storage_unavailable") return new HttpProblem(503, error.code, "Storage unavailable", error.message)
    if (error.code === "ticket_closed") return new HttpProblem(409, error.code, "Ticket closed", error.message)
    if (error.code === "ticket_not_open" || error.code === "ticket_not_in_progress" || error.code === "ticket_not_resolved") return new HttpProblem(409, error.code, "Ticket state conflict", error.message)
  }
  if (error instanceof Error && error.message.startsWith("http_")) return new HttpProblem(400, "request_invalid", "Request invalid", "request is invalid")
  return new HttpProblem(500, "internal_error", "Internal error", "internal server error")
}

type TicketService = ReturnType<typeof createTicketService>

async function dispatchTicketRequest(request: IncomingMessage, response: ServerResponse, path: string, accounts: AccountService, tickets: TicketService): Promise<number | null> {
  const url = new URL(request.url ?? "/", "http://ticket-desk.local")
  if (path === "/v1/tickets") {
    if (request.method === "POST") {
      requireNoQuery(url.searchParams)
      const actor = accounts.authenticate(bearerToken(request))
      const fields = readExactFields(await readJsonBody(request), ["title", "description"])
      const ticket = tickets.createTicket(actor, fields.get("title"), fields.get("description"))
      response.setHeader("Location", `/v1/tickets/${ticket.id}`)
      writeJson(response, 201, ticketDto(ticket))
      return 201
    }
    if (request.method === "GET") {
      const actor = accounts.authenticate(bearerToken(request))
      const pageQuery = readPageQuery(url.searchParams)
      const page = tickets.listTickets(actor, pageQuery.limit, pageQuery.cursor)
      writeJson(response, 200, ticketPageDto(page))
      return 200
    }
    throw methodProblem("POST, GET")
  }

  const match = /^\/v1\/tickets\/([^/]+)(?:\/(comments|take|resolve|reopen))?$/.exec(path)
  const ticketId = match?.[1]
  if (!match || !ticketId) return null
  const actor = accounts.authenticate(bearerToken(request))
  if (match[2] === "comments") {
    if (request.method === "GET") {
      const pageQuery = readPageQuery(url.searchParams)
      const page = tickets.listComments(actor, ticketId, pageQuery.limit, pageQuery.cursor)
      writeJson(response, 200, commentPageDto(page))
      return 200
    }
    if (request.method === "POST") {
      requireNoQuery(url.searchParams)
      const fields = readExactFields(await readJsonBody(request), ["body"])
      const comment = tickets.createComment(actor, ticketId, fields.get("body"))
      writeJson(response, 201, commentDto(comment))
      return 201
    }
    throw methodProblem("GET, POST")
  }
  if (match[2] === "take" || match[2] === "resolve" || match[2] === "reopen") {
    requireNoQuery(url.searchParams)
    if (request.method !== "POST") throw methodProblem("POST")
    const ticket = match[2] === "take"
      ? tickets.take(actor, ticketId)
      : match[2] === "resolve"
        ? tickets.resolve(actor, ticketId)
        : tickets.reopen(actor, ticketId)
    writeJson(response, 200, ticketDto(ticket))
    return 200
  }
  requireNoQuery(url.searchParams)
  if (request.method !== "GET") throw methodProblem("GET")
  writeJson(response, 200, ticketDto(tickets.getTicket(actor, ticketId)))
  return 200
}

function methodProblem(allow: string): HttpProblem {
  return new HttpProblem(405, "method_not_allowed", "Method not allowed", `method is not allowed, allowed methods: ${allow}`)
}

function requireNoQuery(query: URLSearchParams): void {
  if (query.size !== 0) throw new HttpProblem(400, "request_invalid", "Request invalid", "query parameters are not allowed")
}

function readPageQuery(query: URLSearchParams): { limit: string | null; cursor: string | null } {
  for (const key of query.keys()) {
    if (key !== "limit" && key !== "cursor") throw new HttpProblem(400, "request_invalid", "Request invalid", "query parameter is invalid")
  }
  const limits = query.getAll("limit")
  const cursors = query.getAll("cursor")
  if (limits.length > 1 || cursors.length > 1) throw new HttpProblem(400, "request_invalid", "Request invalid", "query parameter is repeated")
  return { limit: limits[0] ?? null, cursor: cursors[0] ?? null }
}

function readExactFields(value: unknown, expectedFields: string[]): Map<string, unknown> {
  if (typeof value !== "object" || value === null || Array.isArray(value)) throw new HttpProblem(400, "request_invalid", "Request invalid", "request body is invalid")
  const fields = Object.keys(value)
  if (fields.length !== expectedFields.length || fields.some((field) => !expectedFields.includes(field))) throw new HttpProblem(400, "request_invalid", "Request invalid", "request body fields are invalid")
  return new Map(expectedFields.map((field) => [field, Reflect.get(value, field)]))
}

function ticketDto(ticket: Ticket): Record<string, unknown> {
  return {
    id: ticket.id,
    title: ticket.title,
    description: ticket.description,
    status: ticket.status,
    ownerId: ticket.ownerId,
    assigneeId: ticket.assigneeId,
    createdAt: new Date(ticket.createdAt).toISOString(),
    updatedAt: new Date(ticket.updatedAt).toISOString(),
    resolvedAt: ticket.resolvedAt === null ? null : new Date(ticket.resolvedAt).toISOString(),
    reopenUntil: ticket.reopenUntil === null ? null : new Date(ticket.reopenUntil).toISOString(),
    closedAt: ticket.closedAt === null ? null : new Date(ticket.closedAt).toISOString(),
  }
}

function commentDto(comment: Comment): Record<string, unknown> {
  return {
    id: comment.id,
    ticketId: comment.ticketId,
    authorId: comment.authorId,
    body: comment.body,
    createdAt: new Date(comment.createdAt).toISOString(),
  }
}

function ticketPageDto(page: TicketPage): Record<string, unknown> {
  return { items: page.items.map(ticketDto), nextCursor: page.nextCursor }
}

function commentPageDto(page: CommentPage): Record<string, unknown> {
  return { items: page.items.map(commentDto), nextCursor: page.nextCursor }
}

function trustedProxyIp(request: IncomingMessage): string {
  const peer = request.socket.remoteAddress ?? ""
  const loopback = peer === "127.0.0.1" || peer === "::1" || peer === "::ffff:127.0.0.1"
  const forwarded = request.headers["x-forwarded-for"]
  if (!loopback || typeof forwarded !== "string" || forwarded.includes(",") || isIP(forwarded) === 0) throw new HttpProblem(400, "request_invalid", "Request invalid", "forwarded client address is invalid")
  return forwarded
}

async function readJsonBody(request: IncomingMessage): Promise<unknown> {
  if (request.headers["content-type"]?.split(";", 1)[0]?.trim().toLowerCase() !== "application/json") throw new HttpProblem(415, "unsupported_media_type", "Unsupported media type", "content type must be application/json")
  if (request.headers["content-encoding"] && request.headers["content-encoding"].toLowerCase() !== "identity") throw new HttpProblem(415, "unsupported_media_type", "Unsupported media type", "content encoding must be identity")
  const chunks: Buffer[] = []
  let size = 0
  for await (const chunk of request) {
    const bytes = Buffer.isBuffer(chunk) ? chunk : Buffer.from(chunk)
    size += bytes.length
    if (size > JSON_BODY_LIMIT_BYTES) throw new HttpProblem(413, "request_too_large", "Request too large", "request body exceeds the size limit")
    chunks.push(bytes)
  }
  try {
    return JSON.parse(new TextDecoder("utf-8", { fatal: true }).decode(Buffer.concat(chunks))) as unknown
  } catch {
    throw new HttpProblem(400, "request_invalid", "Request invalid", "request JSON is invalid")
  }
}

function readCredentials(value: unknown): { email: unknown; password: unknown } {
  if (typeof value !== "object" || value === null || Array.isArray(value)) throw new HttpProblem(400, "request_invalid", "Request invalid", "request body is invalid")
  const fields = Object.keys(value)
  if (fields.length !== 2 || !fields.includes("email") || !fields.includes("password")) throw new HttpProblem(400, "request_invalid", "Request invalid", "request body fields are invalid")
  return { email: Reflect.get(value, "email"), password: Reflect.get(value, "password") }
}

function bearerToken(request: IncomingMessage): string | undefined {
  const authorization = request.headers.authorization
  if (typeof authorization !== "string") return undefined
  const matched = /^Bearer ([A-Za-z0-9_-]{43})$/.exec(authorization)
  return matched?.[1]
}

function writeJson(response: ServerResponse, status: number, body: unknown): void {
  response.statusCode = status
  response.setHeader("Content-Type", "application/json; charset=utf-8")
  response.end(JSON.stringify(body))
}
