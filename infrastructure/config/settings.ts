import { isAbsolute } from "node:path"

export type Settings = {
  databasePath: string
  host: "127.0.0.1"
  port: number
  agentEmail: string
  agentPassword: string
}

export function readSettings(environment: NodeJS.ProcessEnv): Settings {
  const databasePath = environment.DATABASE_PATH
  const rawPort = environment.PORT ?? "3000"
  const agentEmail = environment.AGENT_EMAIL
  const agentPassword = environment.AGENT_PASSWORD
  const port = Number(rawPort)

  if (!databasePath || !isAbsolute(databasePath)) throw new Error("DATABASE_PATH must be an absolute file path")
  if (!Number.isInteger(port) || port < 1 || port > 65535) throw new Error("PORT must be an integer from 1 to 65535")
  if (!agentEmail || !agentPassword) throw new Error("AGENT_EMAIL and AGENT_PASSWORD are required")
  if (agentEmail.length > 254 || !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(agentEmail)) throw new Error("AGENT_EMAIL is invalid")
  if ([...agentPassword].length < 15 || [...agentPassword].length > 128 || Buffer.byteLength(agentPassword, "utf8") > 512) throw new Error("AGENT_PASSWORD is invalid")
  if (/\p{Cs}/u.test(agentPassword)) throw new Error("AGENT_PASSWORD is invalid")

  return { databasePath, host: "127.0.0.1", port, agentEmail: agentEmail.trim().toLowerCase(), agentPassword }
}
