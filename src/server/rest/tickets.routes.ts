import type { FastifyInstance } from "fastify";
import { z } from "zod";
import type { AccountsService } from "../../services/accounts/accounts.types.js";
import { parseDescription, parseTitle } from "../../services/tickets/tickets.rules.js";
import type {
  OpenTicketInput,
  Ticket,
  TicketsError,
  TicketsService,
} from "../../services/tickets/tickets.types.js";
import { actorOf, requireActor } from "./authentication.js";
import { decodeField, invalidRequestProblem } from "./field.decoding.js";
import { NOT_OBJECT_BODY_ERROR, writeProblem, type FieldError, type ProblemRequest } from "./problem.js";

const TICKETS_PATH = "/tickets";
const CREATED_STATUS = 201;

const ticketBodyObject = z.object({ title: z.unknown().optional(), description: z.unknown().optional() });

type TicketDecoding = { ok: true; input: OpenTicketInput } | { ok: false; errors: FieldError[] };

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
    return reply.code(CREATED_STATUS).send(ticketResponse(result.ticket));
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

function problemForTicketsError(error: TicketsError, requestId: string): ProblemRequest {
  switch (error.kind) {
    case "customers_only":
      return { code: "customers_only", requestId };
  }
}

function ticketResponse(ticket: Ticket): Record<string, unknown> {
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
    comments: [],
  };
}
