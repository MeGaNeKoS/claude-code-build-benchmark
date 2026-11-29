import type { DatabaseConnection } from "../../infrastructure/database/database.js";
import type { Role, UserId } from "../../services/accounts/accounts.types.js";
import type {
  Comment,
  Description,
  Ticket,
  TicketId,
  TicketPageQuery,
  TicketStore,
  Title,
  TransitionOutcome,
} from "../../services/tickets/tickets.types.js";

const TICKET_COLUMNS =
  "id, owner_id, title, description, status, assignee_id, resolved_at, created_at, updated_at";
const COMMENT_COLUMNS = "id, ticket_id, author_id, author_role, body, created_at";
const LOOKAHEAD_ROWS = 1;
const SINGLE_ROW = 1;

type CommentRow = {
  id: string;
  ticket_id: TicketId;
  author_id: UserId;
  author_role: string;
  body: string;
  created_at: number;
};

type TicketRow = {
  id: string;
  owner_id: UserId;
  title: string;
  description: string;
  status: Ticket["status"];
  assignee_id: UserId | null;
  resolved_at: number | null;
  created_at: number;
  updated_at: number;
};

type PageParameters = Record<string, string | number>;

type TouchParameters = {
  ticketId: TicketId;
  status: Ticket["status"];
  updatedAt: number;
  previousUpdatedAt: number;
};

type ResolvedBeforeParameters = {
  resolvedAtOrBefore: number;
  limit: number;
};

type TransitionParameters = {
  id: TicketId;
  status: Ticket["status"];
  assigneeId: UserId | null;
  resolvedAt: number | null;
  updatedAt: number;
  previousStatus: Ticket["status"];
  previousUpdatedAt: number;
};

export function createTicketsStore(db: DatabaseConnection): TicketStore {
  const insertTicketStatement = db.prepare(
    "INSERT INTO tickets (id, owner_id, title, description, status, assignee_id, resolved_at, created_at, updated_at) VALUES (@id, @ownerId, @title, @description, @status, @assigneeId, @resolvedAt, @createdAt, @updatedAt)",
  );
  const findTicketStatement = db.prepare<{ id: TicketId }, TicketRow>(
    `SELECT ${TICKET_COLUMNS} FROM tickets WHERE id = @id`,
  );
  const listCommentsStatement = db.prepare<{ ticketId: TicketId }, CommentRow>(
    `SELECT ${COMMENT_COLUMNS} FROM comments WHERE ticket_id = @ticketId ORDER BY created_at ASC, id ASC`,
  );
  const insertCommentStatement = db.prepare(
    "INSERT INTO comments (id, ticket_id, author_id, author_role, body, created_at) VALUES (@id, @ticketId, @authorId, @authorRole, @body, @createdAt)",
  );
  const touchTicketStatement = db.prepare<TouchParameters>(
    "UPDATE tickets SET updated_at = @updatedAt WHERE id = @ticketId AND status = @status AND updated_at = @previousUpdatedAt",
  );
  const listResolvedBeforeStatement = db.prepare<ResolvedBeforeParameters, TicketRow>(
    `SELECT ${TICKET_COLUMNS} FROM tickets WHERE status = 'resolved' AND resolved_at <= @resolvedAtOrBefore ORDER BY resolved_at ASC, id ASC LIMIT @limit`,
  );
  const applyTransitionStatement = db.prepare<TransitionParameters>(
    "UPDATE tickets SET status = @status, assignee_id = @assigneeId, resolved_at = @resolvedAt, updated_at = @updatedAt WHERE id = @id AND status = @previousStatus AND updated_at = @previousUpdatedAt",
  );
  return {
    applyTransition: (previous: Ticket, next: Ticket) => {
      const written = applyTransitionStatement.run({
        id: next.id,
        status: next.status,
        assigneeId: next.assigneeId,
        resolvedAt: next.resolvedAt,
        updatedAt: next.updatedAt,
        previousStatus: previous.status,
        previousUpdatedAt: previous.updatedAt,
      });
      return written.changes === 1 ? "applied" : "stale";
    },
    insertComment: db.transaction((previous: Ticket, comment: Comment): TransitionOutcome => {
      const touched = touchTicketStatement.run({
        ticketId: previous.id,
        status: previous.status,
        updatedAt: comment.createdAt,
        previousUpdatedAt: previous.updatedAt,
      });
      if (touched.changes !== SINGLE_ROW) {
        return "stale";
      }
      insertCommentStatement.run({
        id: comment.id,
        ticketId: comment.ticketId,
        authorId: comment.authorId,
        authorRole: comment.authorRole,
        body: comment.body,
        createdAt: comment.createdAt,
      });
      return "applied";
    }),
    listResolvedBefore: (resolvedAtOrBefore: number, limit: number) =>
      listResolvedBeforeStatement.all({ resolvedAtOrBefore, limit }).map(ticketFromRow),
    findTicket: (id: TicketId) => {
      const row = findTicketStatement.get({ id });
      return row === undefined ? undefined : ticketFromRow(row);
    },
    listComments: (ticketId: TicketId) =>
      listCommentsStatement.all({ ticketId }).map(commentFromRow),
    insertTicket: (ticket: Ticket) => {
      insertTicketStatement.run({
        id: ticket.id,
        ownerId: ticket.ownerId,
        title: ticket.title,
        description: ticket.description,
        status: ticket.status,
        assigneeId: ticket.assigneeId,
        resolvedAt: ticket.resolvedAt,
        createdAt: ticket.createdAt,
        updatedAt: ticket.updatedAt,
      });
    },
    listPage: (query: TicketPageQuery) => {
      const { sql, parameters } = pageStatement(query);
      const rows = db.prepare<PageParameters, TicketRow>(sql).all(parameters);
      const pageRows = rows.slice(0, query.limit);
      return {
        items: pageRows.map(ticketFromRow),
        more: rows.length > query.limit,
      };
    },
  };
}

function pageStatement(query: TicketPageQuery): { sql: string; parameters: PageParameters } {
  const conditions: string[] = [];
  const parameters: PageParameters = { fetchLimit: query.limit + LOOKAHEAD_ROWS };
  if (query.ownerId !== undefined) {
    conditions.push("owner_id = @ownerId");
    parameters.ownerId = query.ownerId;
  }
  if (query.after !== undefined) {
    conditions.push(
      "(created_at < @afterCreatedAt OR (created_at = @afterCreatedAt AND id < @afterId))",
    );
    parameters.afterCreatedAt = query.after.createdAt;
    parameters.afterId = query.after.id;
  }
  const where = conditions.length === 0 ? "" : ` WHERE ${conditions.join(" AND ")}`;
  return {
    sql: `SELECT ${TICKET_COLUMNS} FROM tickets${where} ORDER BY created_at DESC, id DESC LIMIT @fetchLimit`,
    parameters,
  };
}

function ticketFromRow(row: TicketRow): Ticket {
  const ticket = ticketVariantFromRow(row);
  if (ticket === undefined) {
    throw new Error(`ticket ${row.id} is stored in a state no ticket variant allows`);
  }
  return ticket;
}

function ticketVariantFromRow(row: TicketRow): Ticket | undefined {
  const shared = {
    id: row.id,
    title: row.title as Title,
    description: row.description as Description,
    ownerId: row.owner_id,
    createdAt: row.created_at,
    updatedAt: row.updated_at,
  };
  const assigneeId = row.assignee_id;
  const resolvedAt = row.resolved_at;
  switch (row.status) {
    case "open":
      return assigneeId === null && resolvedAt === null
        ? { ...shared, status: "open", assigneeId: null, resolvedAt: null }
        : undefined;
    case "in_progress":
      return assigneeId !== null && resolvedAt === null
        ? { ...shared, status: "in_progress", assigneeId, resolvedAt: null }
        : undefined;
    case "resolved":
      return assigneeId !== null && resolvedAt !== null
        ? { ...shared, status: "resolved", assigneeId, resolvedAt }
        : undefined;
    case "closed":
      return assigneeId !== null && resolvedAt !== null
        ? { ...shared, status: "closed", assigneeId, resolvedAt }
        : undefined;
  }
}

function commentFromRow(row: CommentRow): Comment {
  return {
    id: row.id,
    ticketId: row.ticket_id,
    authorId: row.author_id,
    authorRole: roleFromRow(row.author_role),
    body: row.body,
    createdAt: row.created_at,
  };
}

function roleFromRow(value: string): Role {
  switch (value) {
    case "customer":
    case "agent":
      return value;
    default:
      throw new Error(`stored author role ${value} is not a known role`);
  }
}
