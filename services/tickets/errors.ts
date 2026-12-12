export type TicketErrorCode = "request_invalid" | "forbidden" | "not_found" | "ticket_closed" | "ticket_not_open" | "ticket_not_in_progress" | "ticket_not_resolved" | "storage_unavailable"

export class TicketError extends Error {
  constructor(readonly code: TicketErrorCode, message: string, readonly field?: string) {
    super(message)
  }
}
