export type Logger = {
  info(event: string, fields: Record<string, string | number>): void
  error(event: string, fields: Record<string, string | number>): void
}

export const logger: Logger = {
  info(event, fields) {
    process.stdout.write(`${JSON.stringify({ level: "info", event, ...fields })}\n`)
  },
  error(event, fields) {
    process.stderr.write(`${JSON.stringify({ level: "error", event, ...fields })}\n`)
  },
}
