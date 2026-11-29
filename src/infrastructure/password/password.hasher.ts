import { randomBytes, scrypt, timingSafeEqual } from "node:crypto";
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
const STORED_HASH_PATTERN =
  /^scrypt\$N=(\d+),r=(\d+),p=(\d+),dkLen=(\d+)\$([A-Za-z0-9+/]+={0,2})\$([A-Za-z0-9+/]+={0,2})$/;

export type HashOutcome = { kind: "hashed"; hash: string } | { kind: "overloaded" };

export type VerifyOutcome = { kind: "match" } | { kind: "mismatch" } | { kind: "overloaded" };

export type KeyDerivation = {
  salt: Buffer;
  costN: number;
  blockSizeR: number;
  parallelismP: number;
  keyLength: number;
};

export type DeriveKey = (password: string, derivation: KeyDerivation) => Promise<Buffer>;

export type PasswordHashing = {
  hash(password: string): Promise<HashOutcome>;
  verify(password: string, storedHash: string): Promise<VerifyOutcome>;
  verifyWithoutHash(password: string): Promise<VerifyOutcome>;
};

type StoredHash = {
  derivation: KeyDerivation;
  key: Buffer;
};

type Admission<Value> = { kind: "admitted"; value: Value } | { kind: "overloaded" };

const MATCH: VerifyOutcome = { kind: "match" };
const MISMATCH: VerifyOutcome = { kind: "mismatch" };

export function createPasswordHasher(
  deriveKey: DeriveKey = deriveScryptKey,
  newSalt: () => Buffer = () => randomBytes(SALT_BYTES),
): PasswordHashing {
  const limit = pLimit(MAX_RUNNING_HASHES);
  const admit = <Value>(work: () => Promise<Value>): Promise<Admission<Value>> => admitWork(limit, work);
  return {
    hash: async (password) => {
      const admission = await admit(() => hashPassword(password, deriveKey, newSalt));
      return admission.kind === "overloaded" ? admission : { kind: "hashed", hash: admission.value };
    },
    verify: async (password, storedHash) => {
      const admission = await admit(() => compareWithStoredHash(password, storedHash, deriveKey));
      return admission.kind === "overloaded" ? admission : admission.value;
    },
    verifyWithoutHash: async (password) => {
      const admission = await admit(() => runEqualCostDerivation(password, deriveKey, newSalt));
      return admission.kind === "overloaded" ? admission : admission.value;
    },
  };
}

async function admitWork<Value>(
  limit: ReturnType<typeof pLimit>,
  work: () => Promise<Value>,
): Promise<Admission<Value>> {
  if (limit.activeCount + limit.pendingCount >= MAX_RUNNING_HASHES + MAX_WAITING_HASHES) {
    return { kind: "overloaded" };
  }
  return { kind: "admitted", value: await limit(work) };
}

async function hashPassword(password: string, deriveKey: DeriveKey, newSalt: () => Buffer): Promise<string> {
  const derivation = newDerivation(newSalt());
  const key = await deriveKey(password, derivation);
  return formatHash({ derivation, key });
}

async function compareWithStoredHash(
  password: string,
  storedHash: string,
  deriveKey: DeriveKey,
): Promise<VerifyOutcome> {
  const stored = parseStoredHash(storedHash);
  const derived = await deriveKey(password, stored.derivation);
  return timingSafeEqual(derived, stored.key) ? MATCH : MISMATCH;
}

async function runEqualCostDerivation(
  password: string,
  deriveKey: DeriveKey,
  newSalt: () => Buffer,
): Promise<VerifyOutcome> {
  await deriveKey(password, newDerivation(newSalt()));
  return MISMATCH;
}

function newDerivation(salt: Buffer): KeyDerivation {
  return {
    salt,
    costN: SCRYPT_COST_N,
    blockSizeR: SCRYPT_BLOCK_SIZE_R,
    parallelismP: SCRYPT_PARALLELISM_P,
    keyLength: KEY_BYTES,
  };
}

function formatHash(stored: StoredHash): string {
  const { derivation, key } = stored;
  const parameters = `N=${derivation.costN},r=${derivation.blockSizeR},p=${derivation.parallelismP},dkLen=${derivation.keyLength}`;
  return [HASH_SCHEME, parameters, derivation.salt.toString("base64"), key.toString("base64")].join("$");
}

function parseStoredHash(storedHash: string): StoredHash {
  const match = STORED_HASH_PATTERN.exec(storedHash);
  if (match === null) {
    throw new Error("stored password hash is not in the scrypt format");
  }
  const [, costN, blockSizeR, parallelismP, keyLength, salt, key] = match;
  const stored: StoredHash = {
    derivation: {
      salt: Buffer.from(salt, "base64"),
      costN: Number(costN),
      blockSizeR: Number(blockSizeR),
      parallelismP: Number(parallelismP),
      keyLength: Number(keyLength),
    },
    key: Buffer.from(key, "base64"),
  };
  if (stored.key.length !== stored.derivation.keyLength) {
    throw new Error("stored password hash has a key of the wrong length");
  }
  return stored;
}

function deriveScryptKey(password: string, derivation: KeyDerivation): Promise<Buffer> {
  return new Promise((resolve, reject) => {
    scrypt(
      password,
      derivation.salt,
      derivation.keyLength,
      {
        N: derivation.costN,
        r: derivation.blockSizeR,
        p: derivation.parallelismP,
        maxmem: SCRYPT_MAX_MEMORY_BYTES,
      },
      (error, key) => (error === null ? resolve(key) : reject(error)),
    );
  });
}
