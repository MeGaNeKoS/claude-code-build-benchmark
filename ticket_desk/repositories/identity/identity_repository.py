from ticket_desk.infrastructure.database.sqlite_database import SQLiteDatabase
from ticket_desk.services.identity.models import AgentAccount


class IdentityRepository:
    def __init__(self, database: SQLiteDatabase):
        self.database = database

    def provision_agent(self, email: str, password_hash: str, account_id: str, now: int) -> AgentAccount:
        with self.database.write() as connection:
            existing = connection.execute("SELECT id,email,password_hash,created_at FROM accounts WHERE role='agent'").fetchone()
            if existing is not None:
                if existing["email"] != email:
                    raise ValueError("configured agent email differs from provisioned agent")
                if existing["password_hash"] != password_hash:
                    connection.execute("UPDATE accounts SET password_hash=? WHERE id=?", (password_hash, existing["id"]))
                    connection.execute("DELETE FROM sessions WHERE account_id=?", (existing["id"],))
                    return AgentAccount(existing["id"], email, password_hash, existing["created_at"])
                return AgentAccount(existing["id"], email, existing["password_hash"], existing["created_at"])
            collision = connection.execute("SELECT id FROM accounts WHERE email=?", (email,)).fetchone()
            if collision is not None:
                raise ValueError("configured agent email belongs to an existing account")
            connection.execute("INSERT INTO accounts(id,email,role,password_hash,created_at) VALUES(?,?,'agent',?,?)", (account_id, email, password_hash, now))
            return AgentAccount(account_id, email, password_hash, now)
