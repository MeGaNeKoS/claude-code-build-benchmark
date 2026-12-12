export type TicketErrorCode = "request_invalid" | "forbidden" | "not_found" | "ticket_closed"

export class TicketError extends Error {
  constructor(readonly code: TicketErrorCode, message: string, readonly field?: string) {
    super(message)
  }
}
