import { z } from "zod";

export const LOG_LEVELS = ["fatal", "error", "warn", "info", "debug", "trace", "silent"] as const;

export type LogLevel = (typeof LOG_LEVELS)[number];

export type Config = {
  agentEmail: string;
  agentPassword: string;
  host: string;
  port: number;
  databasePath: string;
  trustProxy: string;
  logLevel: LogLevel;
};

export class ConfigError extends Error {}

const DEFAULT_HOST = "127.0.0.1";
const DEFAULT_PORT = "3000";
const DEFAULT_DATABASE_PATH = "./data/tickets.db";
const DEFAULT_TRUST_PROXY = "127.0.0.1";
const DEFAULT_LOG_LEVEL: LogLevel = "info";
const MIN_PORT = 1;
const MAX_PORT = 65535;

const requiredText = z.string({ error: "is required" }).min(1, "must not be empty");

const portNumber = z
  .string()
  .regex(/^\d+$/, "must be a whole number")
  .transform(Number)
  .pipe(
    z
      .number()
      .int("must be a whole number")
      .min(MIN_PORT, `must be between ${MIN_PORT} and ${MAX_PORT}`)
      .max(MAX_PORT, `must be between ${MIN_PORT} and ${MAX_PORT}`),
  );

const environmentSchema = z.object({
  AGENT_EMAIL: requiredText,
  AGENT_PASSWORD: requiredText,
  HOST: z.string().min(1, "must not be empty").default(DEFAULT_HOST),
  PORT: portNumber.default(Number(DEFAULT_PORT)),
  DATABASE_PATH: z.string().min(1, "must not be empty").default(DEFAULT_DATABASE_PATH),
  TRUST_PROXY: z.string().min(1, "must not be empty").default(DEFAULT_TRUST_PROXY),
  LOG_LEVEL: z
    .enum(LOG_LEVELS, { error: `must be one of ${LOG_LEVELS.join(", ")}` })
    .default(DEFAULT_LOG_LEVEL),
});

export function loadConfig(env: NodeJS.ProcessEnv): Config {
  const result = environmentSchema.safeParse(env);
  if (!result.success) {
    const reasons = result.error.issues.map((issue) => `${String(issue.path[0])} ${issue.message}`);
    throw new ConfigError(reasons.join("; "));
  }
  const values = result.data;
  return {
    agentEmail: values.AGENT_EMAIL,
    agentPassword: values.AGENT_PASSWORD,
    host: values.HOST,
    port: values.PORT,
    databasePath: values.DATABASE_PATH,
    trustProxy: values.TRUST_PROXY,
    logLevel: values.LOG_LEVEL,
  };
}
