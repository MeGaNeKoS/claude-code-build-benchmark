import { randomUUID } from "node:crypto"
import { createServer, type IncomingMessage, type Server, type ServerResponse } from "node:http"
import { isIP } from "node:net"
import type { AccountService } from "../../services/accounts/service.js"
import { AccountError } from "../../services/accounts/errors.js"
import type { Logger } from "../../pkg/logging/logger.js"
import { HttpProblem, writeProblem } from "./problems.js"

const HEADER_TIMEOUT_MS = 5000
const REQUEST_TIMEOUT_MS = 15000
const KEEP_ALIVE_TIMEOUT_MS = 5000
const SOCKET_TIMEOUT_MS = 15000
const JSON_BODY_LIMIT_BYTES = 32768

export function createRestServer(logger: Logger, accounts: AccountService): Server {
  const server = createServer({ maxHeaderSize: 8192 }, (request, response) => void dispatchRequest(request, response, logger, accounts))
  server.headersTimeout = HEADER_TIMEOUT_MS
  server.requestTimeout = REQUEST_TIMEOUT_MS
  server.keepAliveTimeout = KEEP_ALIVE_TIMEOUT_MS
  server.timeout = SOCKET_TIMEOUT_MS
  return server
}

async function dispatchRequest(request: IncomingMessage, response: ServerResponse, logger: Logger, accounts: AccountService): Promise<void> {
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
  return "GET"
}

function routeTemplate(path: string): string {
  if (["/health/live", "/health/ready", "/v1/accounts", "/v1/sessions", "/v1/sessions/current"].includes(path)) return path
  return "unknown"
}

function mapProblem(error: unknown): HttpProblem {
  if (error instanceof HttpProblem) return error
  if (error instanceof AccountError) {
    if (error.code === "request_invalid") return new HttpProblem(400, error.code, "Request invalid", error.message)
    if (error.code === "invalid_credentials" || error.code === "authorization_required") return new HttpProblem(401, error.code, "Unauthorized", error.message)
    if (error.code === "rate_limited") return new HttpProblem(429, error.code, "Too many requests", error.message)
  }
  if (error instanceof Error && error.message.startsWith("http_")) return new HttpProblem(400, "request_invalid", "Request invalid", "request is invalid")
  return new HttpProblem(500, "internal_error", "Internal error", "internal server error")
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
