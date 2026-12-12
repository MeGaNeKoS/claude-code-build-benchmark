export type AccountErrorCode = "request_invalid" | "invalid_credentials" | "authorization_required" | "rate_limited" | "agent_identity_conflict"

export class AccountError extends Error {
  constructor(readonly code: AccountErrorCode, message: string) {
    super(message)
  }
}
