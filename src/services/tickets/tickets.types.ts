import type { Actor, Role, UserId } from "../accounts/accounts.types.js";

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

export type PageSize = number & { readonly brand: "PageSize" };

export type TicketPosition = {
  createdAt: number;
  id: TicketId;
};

export type TicketPageQuery = {
  ownerId?: UserId;
  limit: PageSize;
  after?: TicketPosition;
};

export type TicketPage = {
  items: Ticket[];
  more: boolean;
};

export type CommentId = string;

export type Comment = {
  id: CommentId;
  ticketId: TicketId;
  authorId: UserId;
  authorRole: Role;
  body: string;
  createdAt: number;
};

export type TicketStore = {
  insertTicket(ticket: Ticket): void;
  listPage(query: TicketPageQuery): TicketPage;
  findTicket(id: TicketId): Ticket | undefined;
  listComments(ticketId: TicketId): Comment[];
};

export type ListTicketsRequest = {
  limit: PageSize;
  after?: TicketPosition;
};

export type ListTicketsResult = {
  items: Ticket[];
  next: TicketPosition | null;
};

export type OpenTicketInput = {
  title: Title;
  description: Description;
};

export type TicketsError = { kind: "customers_only" };

export type OpenTicketResult = { ok: true; ticket: OpenTicket } | { ok: false; error: TicketsError };

export type ViewTicketError = { kind: "ticket_not_found" };

export type ViewTicketResult =
  | { ok: true; ticket: Ticket; comments: Comment[] }
  | { ok: false; error: ViewTicketError };

export type TicketsService = {
  openTicket(actor: Actor, input: OpenTicketInput): OpenTicketResult;
  listTickets(actor: Actor, request: ListTicketsRequest): ListTicketsResult;
  viewTicket(actor: Actor, ticketId: TicketId): ViewTicketResult;
};
