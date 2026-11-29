import type { DatabaseConnection } from "../../infrastructure/database/database.js";
import type { Ticket, TicketStore } from "../../services/tickets/tickets.types.js";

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
  };
}
