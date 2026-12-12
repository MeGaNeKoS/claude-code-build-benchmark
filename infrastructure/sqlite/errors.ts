export function isSQLiteBusyError(error: unknown): boolean {
  if (typeof error !== "object" || error === null) return false
  const extendedCode = Reflect.get(error, "errcode")
  const code = Reflect.get(error, "code")
  return (typeof extendedCode === "number" && ((extendedCode & 255) === 5 || (extendedCode & 255) === 6)) || code === "ERR_SQLITE_BUSY" || code === "ERR_SQLITE_LOCKED"
}
