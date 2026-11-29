import type { Actor, Role, UserId } from "../accounts/accounts.types.js";

export type TicketId = string;

export type Title = string & { readonly brand: "Title" };

export type Description = string & { readonly brand: "Description" };

export type CommentBody = string & { readonly brand: "CommentBody" };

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
  insertComment(previous: Ticket, comment: Comment): TransitionOutcome;
  applyTransition(previous: Ticket, next: Ticket): TransitionOutcome;
  listResolvedBefore(resolvedAtOrBefore: number, limit: number): Ticket[];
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

export type TicketNotFoundError = { kind: "ticket_not_found" };

export type ViewTicketResult =
  | { ok: true; ticket: Ticket; comments: Comment[] }
  | { ok: false; error: TicketNotFoundError };

export type TicketRefusal =
  | { kind: "agents_only"; action: TicketEvent["kind"] }
  | { kind: "ticket_not_open"; status: Exclude<Ticket["status"], "open"> }
  | { kind: "ticket_not_in_progress"; status: Exclude<Ticket["status"], "in_progress"> }
  | { kind: "not_assignee" }
  | { kind: "customers_only"; action: "reopen" }
  | { kind: "ticket_not_resolved"; status: Exclude<Ticket["status"], "resolved" | "closed"> }
  | { kind: "reopen_window_passed"; windowEndedAt: number }
  | { kind: "ticket_closed" };

export type TicketEvent = { kind: "take" } | { kind: "resolve" } | { kind: "reopen" } | { kind: "comment" };

export type TransitionResult =
  | { kind: "changed"; ticket: Ticket }
  | { kind: "refused"; refusal: TicketRefusal }
  | { kind: "refused_and_closed"; refusal: TicketRefusal; closed: ResolvedTicket<"closed"> };

export type TransitionOutcome = "applied" | "stale";

export type ChangeTicketResult =
  | { ok: true; ticket: Ticket; comments: Comment[] }
  | { ok: false; error: TicketNotFoundError | TicketRefusal };

export type AddCommentInput = {
  body: CommentBody;
};

export type AddCommentResult =
  | { ok: true; comment: Comment }
  | { ok: false; error: TicketNotFoundError | TicketRefusal };

export type TicketsService = {
  openTicket(actor: Actor, input: OpenTicketInput): OpenTicketResult;
  listTickets(actor: Actor, request: ListTicketsRequest): ListTicketsResult;
  viewTicket(actor: Actor, ticketId: TicketId): ViewTicketResult;
  addComment(actor: Actor, ticketId: TicketId, input: AddCommentInput): AddCommentResult;
  takeTicket(actor: Actor, ticketId: TicketId): ChangeTicketResult;
  resolveTicket(actor: Actor, ticketId: TicketId): ChangeTicketResult;
  reopenTicket(actor: Actor, ticketId: TicketId): ChangeTicketResult;
  closeExpiredTickets(): number;
};
