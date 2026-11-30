# S01 Sign up and sign in

As a customer, I create an account with my email and a password and sign in to get a token; as the operator, I get an agent account from config without any manual step.

## Acceptance criteria

- `POST /accounts` with a valid email and password creates a customer and answers 201 with its id, email, role, and creation time, never the password or its hash.
- `POST /sessions` with the right email and password answers 201 with a bearer token and its expiry 24 hours ahead; a wrong password and an unknown email get the same 401.
- After startup, the configured agent email and password sign in and the token belongs to role `agent`.
- Every refusal is problem+json with a code the architecture document names.
