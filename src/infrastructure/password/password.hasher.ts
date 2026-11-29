import { randomBytes, scrypt } from "node:crypto";
import pLimit from "p-limit";

const SCRYPT_COST_N = 2 ** 15;
const SCRYPT_BLOCK_SIZE_R = 8;
const SCRYPT_PARALLELISM_P = 1;
const SCRYPT_MAX_MEMORY_BYTES = 64 * 1024 * 1024;
const SALT_BYTES = 16;
const KEY_BYTES = 64;
const HASH_SCHEME = "scrypt";
const MAX_RUNNING_HASHES = 4;
const MAX_WAITING_HASHES = 100;

export type HashOutcome = { kind: "hashed"; hash: string } | { kind: "overloaded" };

export type DeriveKey = (password: string, salt: Buffer) => Promise<Buffer>;

export type PasswordHashing = {
  hash(password: string): Promise<HashOutcome>;
};

export function createPasswordHasher(
  deriveKey: DeriveKey = deriveScryptKey,
  newSalt: () => Buffer = () => randomBytes(SALT_BYTES),
): PasswordHashing {
  const limit = pLimit(MAX_RUNNING_HASHES);
  return {
    hash: async (password) => {
      if (limit.activeCount + limit.pendingCount >= MAX_RUNNING_HASHES + MAX_WAITING_HASHES) {
        return { kind: "overloaded" };
      }
      const hash = await limit(() => hashPassword(password, deriveKey, newSalt));
      return { kind: "hashed", hash };
    },
  };
}

async function hashPassword(password: string, deriveKey: DeriveKey, newSalt: () => Buffer): Promise<string> {
  const salt = newSalt();
  const key = await deriveKey(password, salt);
  return formatHash(salt, key);
}

function formatHash(salt: Buffer, key: Buffer): string {
  const parameters = `N=${SCRYPT_COST_N},r=${SCRYPT_BLOCK_SIZE_R},p=${SCRYPT_PARALLELISM_P},dkLen=${KEY_BYTES}`;
  return [HASH_SCHEME, parameters, salt.toString("base64"), key.toString("base64")].join("$");
}

function deriveScryptKey(password: string, salt: Buffer): Promise<Buffer> {
  return new Promise((resolve, reject) => {
    scrypt(
      password,
      salt,
      KEY_BYTES,
      {
        N: SCRYPT_COST_N,
        r: SCRYPT_BLOCK_SIZE_R,
        p: SCRYPT_PARALLELISM_P,
        maxmem: SCRYPT_MAX_MEMORY_BYTES,
      },
      (error, key) => (error === null ? resolve(key) : reject(error)),
    );
  });
}
