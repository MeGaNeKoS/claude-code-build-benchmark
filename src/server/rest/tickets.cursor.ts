import { z } from "zod";
import type { TicketPosition } from "../../services/tickets/tickets.types.js";

const CURSOR_ENCODING = "base64url";
const CURSOR_TEXT_ENCODING = "utf8";

const positionShape = z.object({
  createdAt: z.number().int().nonnegative(),
  id: z.string().min(1),
});

export function encodeCursor(position: TicketPosition): string {
  const json = JSON.stringify({ createdAt: position.createdAt, id: position.id });
  return Buffer.from(json, CURSOR_TEXT_ENCODING).toString(CURSOR_ENCODING);
}

export function decodeCursor(text: string): TicketPosition | undefined {
  const json = Buffer.from(text, CURSOR_ENCODING).toString(CURSOR_TEXT_ENCODING);
  let parsed: unknown;
  try {
    parsed = JSON.parse(json);
  } catch {
    return undefined;
  }
  const position = positionShape.safeParse(parsed);
  return position.success ? position.data : undefined;
}
