import type { DatabaseConnection } from "../../infrastructure/database/database.js";
import type { UserId } from "../../services/accounts/accounts.types.js";
import type {
  Description,
  Ticket,
  TicketPageQuery,
  TicketStore,
  Title,
} from "../../services/tickets/tickets.types.js";

const TICKET_COLUMNS =
  "id, owner_id, title, description, status, assignee_id, resolved_at, created_at, updated_at";
const LOOKAHEAD_ROWS = 1;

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

export function createTicketsStore(db: DatabaseConnection): TicketStore {
  const insertTicketStatement = db.prepare(
    "INSERT INTO tickets (id, owner_id, title, description, status, assignee_id, resolved_at, created_at, updated_at) VALUES (@id, @ownerId, @title, @description, @status, @assigneeId, @resolvedAt, @createdAt, @updatedAt)",
  );
  return {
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
