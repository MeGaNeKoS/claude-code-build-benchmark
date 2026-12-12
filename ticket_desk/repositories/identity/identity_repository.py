from ticket_desk.infrastructure.database.sqlite_database import SQLiteDatabase
from ticket_desk.services.identity.models import AccountCredentials, Actor, AgentAccount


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

    def account_by_email(self, email: str):
        connection = self.database.connect()
        try:
            row = connection.execute("SELECT id,email,role,password_hash FROM accounts WHERE email=?", (email,)).fetchone()
            if row is None:
                return None
            return AccountCredentials(row["id"], row["email"], row["role"], row["password_hash"])
        finally:
            connection.close()

    def agent_password_hash(self) -> str | None:
        connection = self.database.connect()
        try:
            row = connection.execute("SELECT password_hash FROM accounts WHERE role='agent'").fetchone()
            return row[0] if row is not None else None
        finally:
            connection.close()

    def create_customer(self, account_id: str, email: str, password_hash: str, now: int) -> None:
        with self.database.write() as connection:
            connection.execute("INSERT OR IGNORE INTO accounts(id,email,role,password_hash,created_at) VALUES(?,?,'customer',?,?)", (account_id, email, password_hash, now))

    def create_session(self, token_digest: str, account_id: str, expires_at: int) -> None:
        with self.database.write() as connection:
            connection.execute("INSERT INTO sessions(token_digest,account_id,expires_at) VALUES(?,?,?)", (token_digest, account_id, expires_at))

    def actor_for_token(self, token_digest: str, now: int):
        connection = self.database.connect()
        try:
            row = connection.execute("SELECT a.id,a.role FROM sessions s JOIN accounts a ON a.id=s.account_id WHERE s.token_digest=? AND s.expires_at>?", (token_digest, now)).fetchone()
            return Actor(row["id"], row["role"]) if row is not None else None
        finally:
            connection.close()

    def delete_expired_sessions(self, expired_at_or_before: int, count: int) -> int:
        with self.database.write() as connection:
            result = connection.execute("DELETE FROM sessions WHERE token_digest IN (SELECT token_digest FROM sessions WHERE expires_at<=? ORDER BY expires_at LIMIT ?)", (expired_at_or_before, count))
            return result.rowcount
