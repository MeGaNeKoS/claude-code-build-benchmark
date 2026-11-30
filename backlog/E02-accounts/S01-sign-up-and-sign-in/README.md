# Sign up and sign in

As a customer, I can create an account and sign in for a token; as the agent, I can sign in with the account config created for me.

## Acceptance criteria

- A new email and a valid password sign up as a customer; signing in with them returns a token and its expiry 24 hours later.
- Every refusal (bad email, bad password length, taken email, wrong credentials, too many attempts) is problem+json with its own code and a reason in `detail`.
- Unknown email and wrong password give the same answer.
- The agent from config signs in and has the role `agent`; a restart with a new `AGENT_PASSWORD` makes only the new password work.
