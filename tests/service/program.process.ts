import { spawn, type ChildProcess } from "node:child_process";
import { createServer } from "node:net";
import { mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import {
  AGENT_CREDENTIALS,
  sendRequest,
  type HttpResponse,
  type RequestOptions,
} from "./service.harness.js";

const MAIN_PATH = fileURLToPath(new URL("../../../dist/main.js", import.meta.url));
const TEMPORARY_DIRECTORY_PREFIX = "ticket-desk-program-test-";
const DATABASE_FILE_NAME = "tickets.db";
const LOCAL_HOST = "127.0.0.1";
const DEFAULT_LOG_LEVEL = "trace";
const READY_PATH = "/tickets";
const JSON_CONTENT_TYPE = "application/json";
const COMPLETED_REQUEST_LOG = "request completed";
const STARTUP_DEADLINE_MILLISECONDS = 20_000;
const EXIT_DEADLINE_MILLISECONDS = 20_000;
const LOG_DEADLINE_MILLISECONDS = 10_000;
const POLL_INTERVAL_MILLISECONDS = 100;
const CONFIG_VARIABLES = [
  "AGENT_EMAIL",
  "AGENT_PASSWORD",
  "DATABASE_PATH",
  "HOST",
  "PORT",
  "LOG_LEVEL",
  "TRUST_PROXY",
] as const;

export type ConfigVariable = (typeof CONFIG_VARIABLES)[number];

export type ProgramVariables = Partial<Record<ConfigVariable, string | undefined>>;

export type ProgramOptions = {
  databaseDirectory?: string;
  variables?: ProgramVariables;
};

export type ExitStatus = { code: number | null; signal: NodeJS.Signals | null };

export type ProgramRun = {
  port: number;
  baseUrl: string;
  output(): string;
  errorOutput(): string;
  hasExited(): boolean;
  waitForExit(): Promise<ExitStatus>;
  kill(): Promise<void>;
};

export type ProgramProcess = {
  port: number;
  baseUrl: string;
  output(): string;
  errorOutput(): string;
  send(options: RequestOptions): Promise<HttpResponse>;
  stop(): Promise<string>;
};

export function databasePathIn(directory: string): string {
  return join(directory, DATABASE_FILE_NAME);
}

export async function withTemporaryDirectory<Result>(use: (directory: string) => Promise<Result>): Promise<Result> {
  const directory = mkdtempSync(join(tmpdir(), TEMPORARY_DIRECTORY_PREFIX));
  try {
    return await use(directory);
  } finally {
    rmSync(directory, { recursive: true, force: true });
  }
}

export async function spawnProgram(options: ProgramOptions = {}): Promise<ProgramRun> {
  const port = await freePort();
  const ownsDirectory = options.databaseDirectory === undefined;
  const directory = options.databaseDirectory ?? mkdtempSync(join(tmpdir(), TEMPORARY_DIRECTORY_PREFIX));
  const variables: ProgramVariables = {
    ...defaultVariables(directory),
    ...options.variables,
    PORT: String(port),
  };
  const child = spawn(process.execPath, [MAIN_PATH], {
    env: environmentFor(variables),
    stdio: ["ignore", "pipe", "pipe"],
  });
  const output: string[] = [];
  const errors: string[] = [];
  child.stdout.on("data", (chunk: Buffer) => output.push(chunk.toString("utf8")));
  child.stderr.on("data", (chunk: Buffer) => {
    const text = chunk.toString("utf8");
    errors.push(text);
    output.push(text);
  });
  const exited = exitOf(child);

  return {
    port,
    baseUrl: `http://${LOCAL_HOST}:${port}`,
    output: () => output.join(""),
    errorOutput: () => errors.join(""),
    hasExited: () => child.exitCode !== null || child.signalCode !== null,
    waitForExit: () => withDeadline(exited, EXIT_DEADLINE_MILLISECONDS, "the program did not exit before the deadline"),
    kill: async () => {
      if (child.exitCode === null && child.signalCode === null) {
        child.kill();
      }
      await exited;
      if (ownsDirectory) {
        rmSync(directory, { recursive: true, force: true });
      }
    },
  };
}

export async function startProgramProcess(options: ProgramOptions = {}): Promise<ProgramProcess> {
  const run = await spawnProgram(options);
  try {
    await waitUntilListening(run);
  } catch (error) {
    await run.kill();
    throw error;
  }
  return listeningProcess(run);
}

export async function isListening(baseUrl: string): Promise<boolean> {
  try {
    await sendRequest(baseUrl, { method: "GET", path: READY_PATH });
    return true;
  } catch {
    return false;
  }
}

export function postJson(
  program: ProgramProcess,
  path: string,
  value: unknown,
  authorization?: string,
): Promise<HttpResponse> {
  return program.send({
    method: "POST",
    path,
    authorization,
    contentType: JSON_CONTENT_TYPE,
    body: JSON.stringify(value),
  });
}

function listeningProcess(run: ProgramRun): ProgramProcess {
  let requestsSent = 0;
  return {
    port: run.port,
    baseUrl: run.baseUrl,
    output: () => run.output(),
    errorOutput: () => run.errorOutput(),
    send: async (options) => {
      requestsSent += 1;
      return sendRequest(run.baseUrl, options);
    },
    stop: async () => {
      try {
        await waitUntil(
          () => countOccurrences(run.output(), COMPLETED_REQUEST_LOG) >= requestsSent + 1,
          LOG_DEADLINE_MILLISECONDS,
        );
        return run.output();
      } finally {
        await run.kill();
      }
    },
  };
}

async function waitUntilListening(run: ProgramRun): Promise<void> {
  await waitUntil(async () => run.hasExited() || (await isListening(run.baseUrl)), STARTUP_DEADLINE_MILLISECONDS);
  if (!(await isListening(run.baseUrl))) {
    throw new Error(`the program exited before it listened\n${run.errorOutput()}`);
  }
}

function defaultVariables(directory: string): ProgramVariables {
  return {
    AGENT_EMAIL: AGENT_CREDENTIALS.email,
    AGENT_PASSWORD: AGENT_CREDENTIALS.password,
    DATABASE_PATH: databasePathIn(directory),
    HOST: LOCAL_HOST,
    LOG_LEVEL: DEFAULT_LOG_LEVEL,
  };
}

function environmentFor(variables: ProgramVariables): NodeJS.ProcessEnv {
  const environment: NodeJS.ProcessEnv = { ...process.env };
  for (const name of CONFIG_VARIABLES) {
    delete environment[name];
  }
  for (const name of CONFIG_VARIABLES) {
    const value = variables[name];
    if (value !== undefined) {
      environment[name] = value;
    }
  }
  return environment;
}

function exitOf(child: ChildProcess): Promise<ExitStatus> {
  return new Promise((resolve) => {
    child.once("exit", (code, signal) => resolve({ code, signal }));
  });
}

function countOccurrences(text: string, fragment: string): number {
  return text.split(fragment).length - 1;
}

function freePort(): Promise<number> {
  return new Promise((resolve, reject) => {
    const probe = createServer();
    probe.once("error", reject);
    probe.listen(0, LOCAL_HOST, () => {
      const address = probe.address();
      probe.close(() => {
        if (address === null || typeof address === "string") {
          reject(new Error("the probe server did not get a TCP port"));
          return;
        }
        resolve(address.port);
      });
    });
  });
}

function sleep(milliseconds: number): Promise<void> {
  return new Promise((resolve) => setTimeout(resolve, milliseconds));
}

export async function waitUntil(
  condition: () => boolean | Promise<boolean>,
  deadlineMilliseconds: number,
): Promise<void> {
  const deadline = Date.now() + deadlineMilliseconds;
  while (!(await condition())) {
    if (Date.now() > deadline) {
      throw new Error("the condition was not met before the deadline");
    }
    await sleep(POLL_INTERVAL_MILLISECONDS);
  }
}

function withDeadline<Value>(promise: Promise<Value>, milliseconds: number, message: string): Promise<Value> {
  let timer: NodeJS.Timeout | undefined;
  const deadline = new Promise<never>((_, reject) => {
    timer = setTimeout(() => reject(new Error(message)), milliseconds);
  });
  return Promise.race([promise, deadline]).finally(() => clearTimeout(timer));
}
