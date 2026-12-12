import { AccountError } from "./errors.js"
import type { EmailAddress } from "./model.js"

const EMAIL_LIMIT = 254
const PASSWORD_MIN_CODE_POINTS = 15
const PASSWORD_MAX_CODE_POINTS = 128
const PASSWORD_MAX_BYTES = 512

export function parseEmail(value: unknown): EmailAddress {
  if (typeof value !== "string") throw new AccountError("request_invalid", "email is invalid")
  const email = value.trim()
  if (email.length > EMAIL_LIMIT || !/^[A-Za-z0-9.!#$%&'*+/=?^_`{|}~-]+@[A-Za-z0-9](?:[A-Za-z0-9-]*[A-Za-z0-9])?(?:\.[A-Za-z0-9](?:[A-Za-z0-9-]*[A-Za-z0-9])?)+$/.test(email)) {
    throw new AccountError("request_invalid", "email is invalid")
  }
  const [localPart] = email.split("@")
  if (!localPart || localPart.startsWith(".") || localPart.endsWith(".") || localPart.includes("..")) throw new AccountError("request_invalid", "email is invalid")
  return email.toLowerCase()
}

export function parsePassword(value: unknown): string {
  if (typeof value !== "string") throw new AccountError("request_invalid", "password is invalid")
  const codePoints = [...value].length
  if (codePoints < PASSWORD_MIN_CODE_POINTS || codePoints > PASSWORD_MAX_CODE_POINTS || Buffer.byteLength(value, "utf8") > PASSWORD_MAX_BYTES || /[\uD800-\uDBFF](?![\uDC00-\uDFFF])|(?<![\uD800-\uDBFF])[\uDC00-\uDFFF]/u.test(value)) {
    throw new AccountError("request_invalid", "password is invalid")
  }
  return value
}
