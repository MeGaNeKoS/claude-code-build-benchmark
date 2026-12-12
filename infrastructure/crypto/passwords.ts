import { createHash, randomBytes, scrypt as scryptCallback, timingSafeEqual } from "node:crypto"
const SCRYPT_COST = 131072
const SCRYPT_BLOCK_SIZE = 8
const SCRYPT_PARALLELIZATION = 1
const SCRYPT_MAX_MEMORY_BYTES = 268435456
const SALT_BYTES = 16
const DIGEST_BYTES = 32

export async function hashPassword(password: string): Promise<string> {
  const salt = randomBytes(SALT_BYTES)
  const digest = await deriveDigest(password, salt)
  return `scrypt$N=${SCRYPT_COST},r=${SCRYPT_BLOCK_SIZE},p=${SCRYPT_PARALLELIZATION}$${salt.toString("base64url")}$${digest.toString("base64url")}`
}

export async function verifyPassword(password: string, encoded: string): Promise<boolean> {
  const parts = encoded.split("$")
  if (parts.length !== 4 || parts[0] !== "scrypt" || parts[1] !== `N=${SCRYPT_COST},r=${SCRYPT_BLOCK_SIZE},p=${SCRYPT_PARALLELIZATION}`) return false
  const salt = Buffer.from(parts[2] ?? "", "base64url")
  const expected = Buffer.from(parts[3] ?? "", "base64url")
  if (salt.length !== SALT_BYTES || expected.length !== DIGEST_BYTES) return false
  const actual = await deriveDigest(password, salt)
  return timingSafeEqual(actual, expected)
}

function deriveDigest(password: string, salt: Buffer): Promise<Buffer> {
  return new Promise((resolve, reject) => {
    scryptCallback(password, salt, DIGEST_BYTES, { N: SCRYPT_COST, r: SCRYPT_BLOCK_SIZE, p: SCRYPT_PARALLELIZATION, maxmem: SCRYPT_MAX_MEMORY_BYTES }, (error, digest) => {
      if (error) reject(error)
      else resolve(digest)
    })
  })
}

export function createToken(): string {
  return randomBytes(32).toString("base64url")
}

export function digestToken(token: string): string {
  return createHash("sha256").update(token, "utf8").digest("hex")
}

export const passwordCrypto = { hashPassword, verifyPassword, createToken, digestToken }
