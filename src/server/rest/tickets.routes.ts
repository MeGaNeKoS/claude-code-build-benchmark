import type { FastifyInstance } from "fastify";
import { z } from "zod";
import type { AccountsService } from "../../services/accounts/accounts.types.js";
import { parseDescription, parsePageSize, parseTitle } from "../../services/tickets/tickets.rules.js";
import type {
  ListTicketsRequest,
  OpenTicketInput,
  PageSize,
  Ticket,
  TicketPosition,
  TicketsError,
  TicketsService,
} from "../../services/tickets/tickets.types.js";
import { actorOf, requireActor } from "./authentication.js";
import { decodeField, invalidRequestProblem, notStringError, type FieldResult } from "./field.decoding.js";
import { decodeCursor, encodeCursor } from "./tickets.cursor.js";
import { NOT_OBJECT_BODY_ERROR, writeProblem, type FieldError, type ProblemRequest } from "./problem.js";

const TICKETS_PATH = "/tickets";
const CREATED_STATUS = 201;
const OK_STATUS = 200;

const ticketBodyObject = z.object({ title: z.unknown().optional(), description: z.unknown().optional() });
const listQueryObject = z.object({ limit: z.unknown().optional(), cursor: z.unknown().optional() });

type TicketDecoding = { ok: true; input: OpenTicketInput } | { ok: false; errors: FieldError[] };
type ListDecoding = { ok: true; input: ListTicketsRequest } | { ok: false; errors: FieldError[] };

type TicketSummaryBody = {
  id: string;
  title: string;
  description: string;
  status: Ticket["status"];
  ownerId: string;
  assigneeId: string | null;
  createdAt: string;
  updatedAt: string;
  resolvedAt: string | null;
};

export function registerTicketRoutes(
  app: FastifyInstance,
  accounts: AccountsService,
  tickets: TicketsService,
): void {
  app.post(TICKETS_PATH, { onRequest: requireActor(accounts) }, async (request, reply) => {
    const decoding = decodeOpenTicketInput(request.body);
    if (!decoding.ok) {
      return writeProblem(reply, invalidRequestProblem(request.id, decoding.errors));
    }
    const result = tickets.openTicket(actorOf(request), decoding.input);
    if (!result.ok) {
      return writeProblem(reply, problemForTicketsError(result.error, request.id));
    }
    return reply.code(CREATED_STATUS).send(ticketDetail(result.ticket));
  });

  app.get(TICKETS_PATH, { onRequest: requireActor(accounts) }, async (request, reply) => {
    const decoding = decodeListQuery(request.query);
    if (!decoding.ok) {
      return writeProblem(reply, invalidRequestProblem(request.id, decoding.errors));
    }
    const page = tickets.listTickets(actorOf(request), decoding.input);
    return reply.code(OK_STATUS).send({
      items: page.items.map(ticketSummary),
      nextCursor: page.next === null ? null : encodeCursor(page.next),
    });
  });
}

function decodeOpenTicketInput(body: unknown): TicketDecoding {
  const shape = ticketBodyObject.safeParse(body);
  if (!shape.success) {
    return { ok: false, errors: [NOT_OBJECT_BODY_ERROR] };
  }
  const title = decodeField("title", shape.data.title, parseTitle);
  const description = decodeField("description", shape.data.description, parseDescription);
  if (title.ok && description.ok) {
    return { ok: true, input: { title: title.value, description: description.value } };
  }
  return {
    ok: false,
    errors: [title, description].flatMap((field) => (field.ok ? [] : [field.error])),
  };
}

function decodeListQuery(query: unknown): ListDecoding {
  const shape = listQueryObject.parse(query);
  const limit = decodeLimit(shape.limit);
  const after = decodeCursorParameter(shape.cursor);
  if (limit.ok && after.ok) {
    return { ok: true, input: { limit: limit.value, after: after.value } };
  }
  return {
    ok: false,
    errors: [limit, after].flatMap((field) => (field.ok ? [] : [field.error])),
  };
}

function decodeLimit(raw: unknown): FieldResult<PageSize> {
  const text = queryText("limit", raw);
  if (!text.ok) {
    return text;
  }
  const parsed = parsePageSize(text.value);
  if (typeof parsed === "number") {
    return { ok: true, value: parsed };
  }
  return { ok: false, error: { field: "limit", code: parsed.code, detail: parsed.detail } };
}

function decodeCursorParameter(raw: unknown): FieldResult<TicketPosition | undefined> {
  const text = queryText("cursor", raw);
  if (!text.ok) {
    return text;
  }
  if (text.value === undefined) {
    return { ok: true, value: undefined };
  }
  const position = decodeCursor(text.value);
  if (position === undefined) {
    return {
      ok: false,
      error: { field: "cursor", code: "invalid_cursor", detail: "cursor is not a position from a previous page" },
    };
  }
  return { ok: true, value: position };
}

function queryText(field: string, raw: unknown): FieldResult<string | undefined> {
  if (raw === undefined || typeof raw === "string") {
    return { ok: true, value: raw };
  }
  if (Array.isArray(raw)) {
    return { ok: false, error: { field, code: "repeated", detail: `${field} is given more than once` } };
  }
  return { ok: false, error: notStringError(field, raw) };
}

function problemForTicketsError(error: TicketsError, requestId: string): ProblemRequest {
  switch (error.kind) {
    case "customers_only":
      return { code: "customers_only", requestId };
  }
}

function ticketSummary(ticket: Ticket): TicketSummaryBody {
  return {
    id: ticket.id,
    title: ticket.title,
    description: ticket.description,
    status: ticket.status,
    ownerId: ticket.ownerId,
    assigneeId: ticket.assigneeId,
    createdAt: new Date(ticket.createdAt).toISOString(),
    updatedAt: new Date(ticket.updatedAt).toISOString(),
    resolvedAt: ticket.resolvedAt === null ? null : new Date(ticket.resolvedAt).toISOString(),
  };
}

function ticketDetail(ticket: Ticket): TicketSummaryBody & { comments: [] } {
  return { ...ticketSummary(ticket), comments: [] };
}
