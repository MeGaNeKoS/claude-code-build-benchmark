import { readdir, readFile } from "node:fs/promises"
import { join } from "node:path"
import { DatabaseSync } from "node:sqlite"

const BUSY_TIMEOUT_MS = 100
const MIGRATION_TABLE = "schema_migrations"

export class DatabaseStartupError extends Error {
  constructor(readonly reason: "database_open_failed" | "migration_failed") {
    super(reason)
  }
}

export async function openDatabase(databasePath: string, migrationsPath: string): Promise<DatabaseSync> {
  let database: DatabaseSync | null = null
  let reason: DatabaseStartupError["reason"] = "database_open_failed"
  try {
    database = new DatabaseSync(databasePath, { timeout: BUSY_TIMEOUT_MS })
    database.exec("PRAGMA foreign_keys = ON; PRAGMA journal_mode = WAL; PRAGMA synchronous = FULL;")
    reason = "migration_failed"
    applyMigrations(database, await loadMigrations(migrationsPath))
    return database
  } catch {
    database?.close()
    throw new DatabaseStartupError(reason)
  }
}

export function isDatabaseReady(database: DatabaseSync): boolean {
  try {
    database.prepare(`SELECT version FROM ${MIGRATION_TABLE} ORDER BY version DESC LIMIT 1`).get()
    return true
  } catch {
    return false
  }
}

async function loadMigrations(migrationsPath: string): Promise<Array<{ version: number; sql: string }>> {
  const names = (await readdir(migrationsPath)).filter((name) => /^\d+_[a-z0-9_]+\.sql$/.test(name)).sort()
  return Promise.all(names.map(async (name) => ({ version: Number(name.split("_")[0]), sql: await readFile(join(migrationsPath, name), "utf8") })))
}

function applyMigrations(database: DatabaseSync, migrations: Array<{ version: number; sql: string }>): void {
  database.exec(`CREATE TABLE IF NOT EXISTS ${MIGRATION_TABLE} (version INTEGER PRIMARY KEY, applied_at INTEGER NOT NULL) STRICT`)
  const current = database.prepare(`SELECT COALESCE(MAX(version), 0) AS version FROM ${MIGRATION_TABLE}`).get() as { version: number }
  const latest = migrations.at(-1)?.version ?? 0
  if (current.version > latest) throw new Error("database schema is newer than this service")

  for (const migration of migrations) {
    if (migration.version <= current.version) continue
    database.exec("BEGIN IMMEDIATE")
    try {
      database.exec(migration.sql)
      database.prepare(`INSERT INTO ${MIGRATION_TABLE} (version, applied_at) VALUES (?, ?)`).run(migration.version, Date.now())
      database.exec("COMMIT")
    } catch (error) {
      database.exec("ROLLBACK")
      throw error
    }
  }
}
