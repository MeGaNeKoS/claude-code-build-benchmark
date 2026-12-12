import type { ServerResponse } from "node:http"

export type ProblemField = { field: string; message: string }
export type ProblemDetails = {
  type: string
  title: string
  status: number
  detail: string
  instance: string
  code: string
  request_id: string
  errors: ProblemField[]
}

export class HttpProblem extends Error {
  constructor(readonly status: number, readonly code: string, readonly title: string, detail: string, readonly errors: ProblemField[] = [], readonly closeConnection = false) {
    super(detail)
  }
}

export function writeProblem(response: ServerResponse, problem: HttpProblem, requestId: string, allow?: string): void {
  const body: ProblemDetails = {
    type: `urn:ticket-desk:problem:${problem.code.replaceAll("_", "-")}`,
    title: problem.title,
    status: problem.status,
    detail: problem.message,
    instance: `/problems/${requestId}`,
    code: problem.code,
    request_id: requestId,
    errors: problem.errors,
  }
  response.statusCode = problem.status
  response.setHeader("Content-Type", "application/problem+json; charset=utf-8")
  if (problem.status === 401) response.setHeader("WWW-Authenticate", "Bearer")
  if (problem.status === 429) response.setHeader("Retry-After", "60")
  if (allow) response.setHeader("Allow", allow)
  response.end(JSON.stringify(body))
}
