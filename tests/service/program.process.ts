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
const LOG_LEVEL = "trace";
const READY_PATH = "/tickets";
const COMPLETED_REQUEST_LOG = "request completed";
const STARTUP_DEADLINE_MILLISECONDS = 20_000;
const LOG_DEADLINE_MILLISECONDS = 10_000;
const POLL_INTERVAL_MILLISECONDS = 100;

export type ProgramProcess = {
  baseUrl: string;
  send(options: RequestOptions): Promise<HttpResponse>;
  stop(): Promise<string>;
};

export async function startProgramProcess(): Promise<ProgramProcess> {
  const directory = mkdtempSync(join(tmpdir(), TEMPORARY_DIRECTORY_PREFIX));
  const port = await freePort();
  const baseUrl = `http://${LOCAL_HOST}:${port}`;
  const output: string[] = [];
  const child = spawn(process.execPath, [MAIN_PATH], {
    env: {
      ...process.env,
      AGENT_EMAIL: AGENT_CREDENTIALS.email,
      AGENT_PASSWORD: AGENT_CREDENTIALS.password,
      DATABASE_PATH: join(directory, DATABASE_FILE_NAME),
      HOST: LOCAL_HOST,
      PORT: String(port),
      LOG_LEVEL,
    },
    stdio: ["ignore", "pipe", "pipe"],
  });
  child.stdout.on("data", (chunk: Buffer) => output.push(chunk.toString("utf8")));
  child.stderr.on("data", (chunk: Buffer) => output.push(chunk.toString("utf8")));
  const logText = () => output.join("");

  const release = async (): Promise<void> => {
    child.kill();
    await exited(child);
    rmSync(directory, { recursive: true, force: true });
  };

  try {
    await waitUntil(() => answersOnce(baseUrl), STARTUP_DEADLINE_MILLISECONDS);
  } catch (error) {
    await release();
    throw error;
  }

  let requestsSent = 0;
  return {
    baseUrl,
    send: async (options) => {
      requestsSent += 1;
      return sendRequest(baseUrl, options);
    },
    stop: async () => {
      try {
        await waitUntil(
          () => countOccurrences(logText(), COMPLETED_REQUEST_LOG) >= requestsSent + 1,
          LOG_DEADLINE_MILLISECONDS,
        );
        child.kill("SIGINT");
        await exited(child);
        return logText();
      } finally {
        await release();
      }
    },
  };
}

async function answersOnce(baseUrl: string): Promise<boolean> {
  try {
    await sendRequest(baseUrl, { method: "GET", path: READY_PATH });
    return true;
  } catch {
    return false;
  }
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

async function waitUntil(condition: () => boolean | Promise<boolean>, deadlineMilliseconds: number): Promise<void> {
  const deadline = Date.now() + deadlineMilliseconds;
  while (!(await condition())) {
    if (Date.now() > deadline) {
      throw new Error("the condition was not met before the deadline");
    }
    await sleep(POLL_INTERVAL_MILLISECONDS);
  }
}

function exited(child: ChildProcess): Promise<void> {
  return new Promise((resolve) => {
    if (child.exitCode !== null || child.signalCode !== null) {
      resolve();
      return;
    }
    child.once("exit", () => resolve());
  });
}
