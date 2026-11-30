# E03 Tickets

Customers open tickets and talk about them in comments; the agent works them from open to resolved; the opener can reopen a resolved ticket for 7 days, then it is closed and nothing on it changes. A change that does not make sense is refused with a clear reason.

Decision: one status type with the values `open`, `in_progress`, `resolved`, `closed` and one transition function in `services/tickets` own every status change; the store writes a change only where the stored status still matches; closing needs no background job, because the service closes every ticket past its window, by the request clock, before any ticket read or write.
