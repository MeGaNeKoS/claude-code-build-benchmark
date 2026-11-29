import type { FastifyInstance } from "fastify";
import { z } from "zod";
import type { AccountsService } from "../../services/accounts/accounts.types.js";
import {
  parseCommentBody,
  parseDescription,
  parsePageSize,
  parseTitle,
} from "../../services/tickets/tickets.rules.js";
import type {
  AddCommentInput,
  Comment,
  ListTicketsRequest,
  OpenTicketInput,
  PageSize,
  Ticket,
  TicketNotFoundError,
  TicketPosition,
  TicketRefusal,
  TicketsError,
  TicketsService,
} from "../../services/tickets/tickets.types.js";
import { actorOf, requireActor } from "./authentication.js";
import { decodeField, invalidRequestProblem, notStringError, type FieldResult } from "./field.decoding.js";
import { decodeCursor, encodeCursor } from "./tickets.cursor.js";
import { NOT_OBJECT_BODY_ERROR, writeProblem, type FieldError, type ProblemRequest } from "./problem.js";

const TICKETS_PATH = "/tickets";
const TICKET_PATH = "/tickets/:id";
const TICKET_COMMENTS_PATH = "/tickets/:id/comments";
const TICKET_TAKE_PATH = "/tickets/:id/take";
const TICKET_RESOLVE_PATH = "/tickets/:id/resolve";
const TICKET_REOPEN_PATH = "/tickets/:id/reopen";
const CREATED_STATUS = 201;
const OK_STATUS = 200;
const TICKET_NOT_FOUND_DETAIL = "no ticket matches this id";

const ticketBodyObject = z.object({ title: z.unknown().optional(), description: z.unknown().optional() });
const listQueryObject = z.object({ limit: z.unknown().optional(), cursor: z.unknown().optional() });
const commentBodyObject = z.object({ body: z.unknown().optional() });

type TicketDecoding = { ok: true; input: OpenTicketInput } | { ok: false; errors: FieldError[] };
type ListDecoding = { ok: true; input: ListTicketsRequest } | { ok: false; errors: FieldError[] };
type CommentDecoding = { ok: true; input: AddCommentInput } | { ok: false; errors: FieldError[] };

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

type CommentBody = {
  id: string;
  ticketId: string;
  authorId: string;
  authorRole: Comment["authorRole"];
  body: string;
  createdAt: string;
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
    return reply.code(CREATED_STATUS).send(ticketDetail(result.ticket, []));
  });

  app.get<{ Params: { id: string } }>(TICKET_PATH, { onRequest: requireActor(accounts) }, async (request, reply) => {
    const result = tickets.viewTicket(actorOf(request), request.params.id);
    if (!result.ok) {
      return writeProblem(reply, problemForTicketNotFound(result.error, request.id));
    }
    return reply.code(OK_STATUS).send(ticketDetail(result.ticket, result.comments));
  });

  app.post<{ Params: { id: string } }>(
    TICKET_COMMENTS_PATH,
    { onRequest: requireActor(accounts) },
    async (request, reply) => {
      const decoding = decodeCommentInput(request.body);
      if (!decoding.ok) {
        return writeProblem(reply, invalidRequestProblem(request.id, decoding.errors));
      }
      const result = tickets.addComment(actorOf(request), request.params.id, decoding.input);
      if (!result.ok) {
        return writeProblem(reply, problemForTransitionError(result.error, request.id));
      }
      return reply.code(CREATED_STATUS).send(commentBody(result.comment));
    },
  );

  app.post<{ Params: { id: string } }>(TICKET_TAKE_PATH, { onRequest: requireActor(accounts) }, async (request, reply) => {
    const result = tickets.takeTicket(actorOf(request), request.params.id);
    if (!result.ok) {
      return writeProblem(reply, problemForTransitionError(result.error, request.id));
    }
    return reply.code(OK_STATUS).send(ticketDetail(result.ticket, result.comments));
  });

  app.post<{ Params: { id: string } }>(
    TICKET_RESOLVE_PATH,
    { onRequest: requireActor(accounts) },
    async (request, reply) => {
      const result = tickets.resolveTicket(actorOf(request), request.params.id);
      if (!result.ok) {
        return writeProblem(reply, problemForTransitionError(result.error, request.id));
      }
      return reply.code(OK_STATUS).send(ticketDetail(result.ticket, result.comments));
    },
  );

  app.post<{ Params: { id: string } }>(
    TICKET_REOPEN_PATH,
    { onRequest: requireActor(accounts) },
    async (request, reply) => {
      const result = tickets.reopenTicket(actorOf(request), request.params.id);
      if (!result.ok) {
        return writeProblem(reply, problemForTransitionError(result.error, request.id));
      }
      return reply.code(OK_STATUS).send(ticketDetail(result.ticket, result.comments));
    },
  );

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

function decodeCommentInput(body: unknown): CommentDecoding {
  const shape = commentBodyObject.safeParse(body);
  if (!shape.success) {
    return { ok: false, errors: [NOT_OBJECT_BODY_ERROR] };
  }
  const text = decodeField("body", shape.data.body, parseCommentBody);
  if (!text.ok) {
    return { ok: false, errors: [text.error] };
  }
  return { ok: true, input: { body: text.value } };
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

function problemForTransitionError(error: TicketNotFoundError | TicketRefusal, requestId: string): ProblemRequest {
  switch (error.kind) {
    case "ticket_not_found":
      return problemForTicketNotFound(error, requestId);
    case "agents_only":
      return { code: "agents_only", requestId, detail: `only agents ${error.action} tickets` };
    case "ticket_not_open":
      return {
        code: "ticket_not_open",
        requestId,
        detail: `the ticket is ${error.status}; only an open ticket can be taken`,
      };
    case "ticket_not_in_progress":
      return {
        code: "ticket_not_in_progress",
        requestId,
        detail: `the ticket is ${error.status}; only an in_progress ticket can be resolved`,
      };
    case "not_assignee":
      return { code: "not_assignee", requestId };
    case "customers_only":
      return { code: "customers_only", requestId, detail: "only the ticket's owner reopens it" };
    case "ticket_not_resolved":
      return {
        code: "ticket_not_resolved",
        requestId,
        detail: `the ticket is ${error.status}; only a resolved ticket can be reopened`,
      };
    case "reopen_window_passed":
      return {
        code: "reopen_window_passed",
        requestId,
        detail: `the 7 day reopen window ended at ${new Date(error.windowEndedAt).toISOString()}`,
      };
    case "ticket_closed":
      return { code: "ticket_closed", requestId, detail: "the ticket is closed and nothing on it changes" };
  }
}

function problemForTicketNotFound(error: TicketNotFoundError, requestId: string): ProblemRequest {
  switch (error.kind) {
    case "ticket_not_found":
      return { code: "not_found", requestId, detail: TICKET_NOT_FOUND_DETAIL };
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

function ticketDetail(ticket: Ticket, comments: Comment[]): TicketSummaryBody & { comments: CommentBody[] } {
  return { ...ticketSummary(ticket), comments: comments.map(commentBody) };
}

function commentBody(comment: Comment): CommentBody {
  return {
    id: comment.id,
    ticketId: comment.ticketId,
    authorId: comment.authorId,
    authorRole: comment.authorRole,
    body: comment.body,
    createdAt: new Date(comment.createdAt).toISOString(),
  };
}
