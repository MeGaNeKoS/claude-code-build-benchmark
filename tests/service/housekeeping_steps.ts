import { createHash } from "node:crypto";
import type { DatabaseConnection } from "../../src/infrastructure/database/database.js";
import type { ServiceHarness } from "./service.harness.js";

const HOUSEKEEPING_RUN_MESSAGE = "housekeeping ran";
const HOUSEKEEPING_FAILURE_MESSAGE = "housekeeping run failed";

export type HousekeepingLine = { msg: string; closed?: number; purged?: number; err?: { message?: string } };

export function runHousekeepingOnce(service: ServiceHarness): void {
  service.startHousekeeping().stop();
}

export function sha256Hex(token: string): string {
  return createHash("sha256").update(token).digest("hex");
}

export function sessionTokenHashes(database: DatabaseConnection): string[] {
  const rows = database.prepare("SELECT token_hash FROM sessions ORDER BY token_hash").all() as {
    token_hash: string;
  }[];
  return rows.map((row) => row.token_hash);
}

export function setResolvedAt(database: DatabaseConnection, ticketId: string, resolvedAtMilliseconds: number): void {
  database.prepare("UPDATE tickets SET resolved_at = ? WHERE id = ?").run(resolvedAtMilliseconds, ticketId);
}

export function ticketStatusCount(database: DatabaseConnection, status: string): number {
  const row = database.prepare("SELECT COUNT(*) AS count FROM tickets WHERE status = ?").get(status) as {
    count: number;
  };
  return row.count;
}

export function housekeepingLines(output: string): HousekeepingLine[] {
  const lines: HousekeepingLine[] = [];
  for (const text of output.split("\n")) {
    if (text.startsWith("{")) {
      const line = JSON.parse(text) as HousekeepingLine;
      if (line.msg === HOUSEKEEPING_RUN_MESSAGE || line.msg === HOUSEKEEPING_FAILURE_MESSAGE) {
        lines.push(line);
      }
    }
  }
  return lines;
}

export function hasFailureLine(output: string): boolean {
  return housekeepingLines(output).some((line) => line.msg === HOUSEKEEPING_FAILURE_MESSAGE);
}

export function countRunLines(output: string): number {
  return housekeepingLines(output).filter((line) => line.msg === HOUSEKEEPING_RUN_MESSAGE).length;
}
