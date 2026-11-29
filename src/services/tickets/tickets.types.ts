import type { Actor, UserId } from "../accounts/accounts.types.js";

export type TicketId = string;

export type Title = string & { readonly brand: "Title" };

export type Description = string & { readonly brand: "Description" };

type TicketBase = {
  id: TicketId;
  title: Title;
  description: Description;
  ownerId: UserId;
  createdAt: number;
  updatedAt: number;
};

export type OpenTicket = TicketBase & {
  status: "open";
  assigneeId: null;
  resolvedAt: null;
};

export type InProgressTicket = TicketBase & {
  status: "in_progress";
  assigneeId: UserId;
  resolvedAt: null;
};

export type ResolvedTicket<Status extends "resolved" | "closed"> = TicketBase & {
  status: Status;
  assigneeId: UserId;
  resolvedAt: number;
};

export type Ticket = OpenTicket | InProgressTicket | ResolvedTicket<"resolved"> | ResolvedTicket<"closed">;

export type TicketStore = {
  insertTicket(ticket: Ticket): void;
};

export type OpenTicketInput = {
  title: Title;
  description: Description;
};

export type TicketsError = { kind: "customers_only" };

export type OpenTicketResult = { ok: true; ticket: OpenTicket } | { ok: false; error: TicketsError };

export type TicketsService = {
  openTicket(actor: Actor, input: OpenTicketInput): OpenTicketResult;
};
