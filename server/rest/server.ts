import { randomUUID } from "node:crypto"
import { createServer, type IncomingMessage, type Server, type ServerResponse } from "node:http"
import type { Logger } from "../../pkg/logging/logger.js"
import { HttpProblem, writeProblem } from "./problems.js"

const HEADER_TIMEOUT_MS = 5000
const REQUEST_TIMEOUT_MS = 15000
const KEEP_ALIVE_TIMEOUT_MS = 5000
const SOCKET_TIMEOUT_MS = 15000

export function createRestServer(logger: Logger): Server {
  const server = createServer({ maxHeaderSize: 8192 }, (request, response) => dispatchRequest(request, response, logger))
  server.headersTimeout = HEADER_TIMEOUT_MS
  server.requestTimeout = REQUEST_TIMEOUT_MS
  server.keepAliveTimeout = KEEP_ALIVE_TIMEOUT_MS
  server.timeout = SOCKET_TIMEOUT_MS
  return server
}

function dispatchRequest(request: IncomingMessage, response: ServerResponse, logger: Logger): void {
  const requestId = randomUUID()
  const startedAt = Date.now()
  const requestedPath = request.url?.split("?", 1)[0] ?? ""
  const route = requestedPath === "/health/live" || requestedPath === "/health/ready" ? requestedPath : "unknown"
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
    throw new HttpProblem(404, "not_found", "Not found", "route was not found")
  } catch (error) {
    const problem = error instanceof HttpProblem ? error : new HttpProblem(500, "internal_error", "Internal error", "internal server error")
    if (!(error instanceof HttpProblem)) logger.error("http_internal_error", { request_id: requestId, cause: error instanceof Error ? error.name : "unknown" })
    writeProblem(response, problem, requestId, problem.status === 405 ? "GET" : undefined)
    finish(problem.status)
  }
}

function writeJson(response: ServerResponse, status: number, body: unknown): void {
  response.statusCode = status
  response.setHeader("Content-Type", "application/json; charset=utf-8")
  response.end(JSON.stringify(body))
}
