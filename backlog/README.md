# Ticket desk

A support ticket backend: customers sign up with email and password, sign in for a bearer token, open tickets, comment on them, and see their own; the one agent, seeded from config, sees every ticket, takes open ones, and resolves them; a customer can reopen a resolved ticket for 7 days, after which it is closed for good. JSON over HTTP, SQLite, one instance behind a TLS proxy.
