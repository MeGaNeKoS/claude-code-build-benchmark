# E03 Tickets

Customers open tickets and talk about them; agents work them through to resolution; a resolved ticket can be reopened for 7 days and is then closed for good.

A ticket's status is one stored value: `open`, `in_progress`, `resolved`, or `closed`. One transition function in the tickets service takes the current ticket, the action, the actor, and the current time, and returns the next ticket or a refusal with its reason. Every status write is a conditional update on the status it was read in, so two racing changes cannot both land.
