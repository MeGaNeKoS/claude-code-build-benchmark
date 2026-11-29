import Database from "better-sqlite3";
import { mkdirSync, readdirSync, readFileSync } from "node:fs";
import { dirname, join } from "node:path";

export type DatabaseConnection = Database.Database;

const BUSY_TIMEOUT_MILLISECONDS = 5000;
const MIGRATION_FILE_PATTERN = /^(\d{4})_[a-z0-9_]+\.sql$/;

type MigrationFile = {
  version: number;
  fileName: string;
};

export function openDatabase(path: string): DatabaseConnection {
  mkdirSync(dirname(path), { recursive: true });
  const db = new Database(path);
  try {
    db.pragma("journal_mode = WAL");
    db.pragma("foreign_keys = ON");
    db.pragma(`busy_timeout = ${BUSY_TIMEOUT_MILLISECONDS}`);
    return db;
  } catch (error) {
    db.close();
    throw error;
  }
}

export function applyMigrations(db: DatabaseConnection, directory: string): number {
  const migrations = listMigrationFiles(directory);
  const appliedVersion = db.pragma("user_version", { simple: true }) as number;
  const pending = migrations.filter((migration) => migration.version > appliedVersion);
  for (const migration of pending) {
    applyMigration(db, directory, migration);
  }
  return pending.length;
}

function listMigrationFiles(directory: string): MigrationFile[] {
  const migrations = readdirSync(directory)
    .map(parseMigrationFileName)
    .sort((first, second) => first.version - second.version);
  migrations.forEach((migration, index) => {
    const expectedVersion = index + 1;
    if (migration.version !== expectedVersion) {
      throw new Error(
        `migration numbers must run 1, 2, 3 without a gap; expected ${expectedVersion}, found ${migration.version} in ${migration.fileName}`,
      );
    }
  });
  return migrations;
}

function parseMigrationFileName(fileName: string): MigrationFile {
  const match = MIGRATION_FILE_PATTERN.exec(fileName);
  if (match === null) {
    throw new Error(`migration file name must match NNNN_<name>.sql: ${fileName}`);
  }
  return { version: Number(match[1]), fileName };
}

function applyMigration(db: DatabaseConnection, directory: string, migration: MigrationFile): void {
  const sql = readFileSync(join(directory, migration.fileName), "utf8");
  const applyInTransaction = db.transaction(() => {
    db.exec(sql);
    db.pragma(`user_version = ${migration.version}`);
  });
  applyInTransaction();
}
