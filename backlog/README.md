# Ticket Desk

Ticket Desk is a support ticket backend: one Rust service with JSON over HTTP and one SQLite file, run as a single instance behind a proxy that terminates TLS. Customers sign up with email and password, sign in for a bearer token, open tickets, comment on them, see their own tickets, and reopen a resolved ticket within 7 days. Agents see every ticket, take an open one, and resolve it. One agent account comes from config at startup.

Each accepted task ends in one signed commit on `main`. Nothing is pushed.
