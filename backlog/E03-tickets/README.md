# Tickets

Customers open tickets, comment on them, and see their own; agents see every ticket, take open ones, and resolve them; a customer can reopen a resolved ticket for 7 days, after which it is closed for good. Any change that does not fit the ticket's state or the caller's role is refused with a reason.

Architecture: one ticket state type (`open`, `in_progress`, `resolved`, `closed`) and one transition function in the tickets service own every state change and every refusal; the store applies each change as a conditional update so concurrent writers cannot both win.
