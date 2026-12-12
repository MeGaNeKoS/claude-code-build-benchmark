export type Logger = {
  info(event: string, fields: Record<string, string | number>): void
  error(event: string, fields: Record<string, string | number>): void
}

const SENSITIVE_FIELD = /(authorization|password|token|email|body|url|secret|credential|cookie)/i

export const logger: Logger = {
  info(event, fields) {
    process.stdout.write(`${JSON.stringify({ level: "info", event, ...safeFields(fields) })}\n`)
  },
  error(event, fields) {
    process.stderr.write(`${JSON.stringify({ level: "error", event, ...safeFields(fields) })}\n`)
  },
}

function safeFields(fields: Record<string, string | number>): Record<string, string | number> {
  return Object.fromEntries(Object.entries(fields).filter(([key]) => !SENSITIVE_FIELD.test(key)))
}
