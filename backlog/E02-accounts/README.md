# E02 Accounts

People sign up with an email and a password, sign in for a token, and sign out. Repeated failed sign ins for one email are held off. One admin exists from configuration.

Architecture decision: the service owns accounts. Passwords are hashed with PBKDF2 from the standard library; tokens are random and stored only as their hash. No outside identity provider.
