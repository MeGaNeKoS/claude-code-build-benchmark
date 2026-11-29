import type { Clock } from "../../pkg/clock/clock.js";
import type { Email } from "./accounts.types.js";

const MAX_FAILURES_PER_WINDOW = 5;
const FAILURE_WINDOW_MILLISECONDS = 15 * 60 * 1000;
const MAX_TRACKED_EMAILS = 10_000;
const MILLISECONDS_PER_SECOND = 1000;

type FailureWindow = {
  startedAt: number;
  failures: number;
};

export type AttemptLock = { kind: "open" } | { kind: "locked"; retryAfterSeconds: number };

export type SignInAttempts = {
  lockFor(email: Email): AttemptLock;
  recordFailure(email: Email): void;
};

export function createSignInAttempts(clock: Clock): SignInAttempts {
  const windows = new Map<Email, FailureWindow>();
  return {
    lockFor: (email) => {
      const now = clock.nowMilliseconds();
      return lockOf(liveWindow(windows, email, now), now);
    },
    recordFailure: (email) => {
      recordFailureIn(windows, email, clock.nowMilliseconds());
    },
  };
}

function lockOf(window: FailureWindow | undefined, now: number): AttemptLock {
  if (window === undefined || window.failures < MAX_FAILURES_PER_WINDOW) {
    return { kind: "open" };
  }
  const secondsLeft = Math.ceil((windowEnd(window) - now) / MILLISECONDS_PER_SECOND);
  return { kind: "locked", retryAfterSeconds: Math.max(1, secondsLeft) };
}

function windowEnd(window: FailureWindow): number {
  return window.startedAt + FAILURE_WINDOW_MILLISECONDS;
}

function liveWindow(windows: Map<Email, FailureWindow>, email: Email, now: number): FailureWindow | undefined {
  const window = windows.get(email);
  return window !== undefined && now < windowEnd(window) ? window : undefined;
}

function recordFailureIn(windows: Map<Email, FailureWindow>, email: Email, now: number): void {
  const window = liveWindow(windows, email, now);
  if (window !== undefined) {
    window.failures += 1;
    return;
  }
  windows.delete(email);
  makeRoomFor(windows, now);
  windows.set(email, { startedAt: now, failures: 1 });
}

function makeRoomFor(windows: Map<Email, FailureWindow>, now: number): void {
  if (windows.size < MAX_TRACKED_EMAILS) {
    return;
  }
  for (const [email, window] of windows) {
    if (now >= windowEnd(window)) {
      windows.delete(email);
    }
  }
  const oldest = windows.keys().next();
  if (windows.size >= MAX_TRACKED_EMAILS && !oldest.done) {
    windows.delete(oldest.value);
  }
}
