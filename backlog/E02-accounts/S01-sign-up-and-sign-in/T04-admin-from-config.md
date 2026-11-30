---
status: done
owner: repo-implementer
depends_on: [E02/S01/T02]
---

# T04 Admin from config

## Done when

- After startup, the configured admin email signs in with the configured password, and `GET /v1/me` shows role `admin`.
- A restart with a different configured password: the new password signs in and the old one answers 401.
- A restart with a different configured admin email: the new account is admin and the previous admin account is `member`, so exactly one account is admin.
- An existing member account whose email becomes the configured admin email is promoted and takes the configured password.
- A configured admin email or password that breaks the sign up rules stops startup with a nonzero exit naming the variable.
- Sign up has no way to create an admin: a body asking for a role is refused with 400 as an unknown field.
