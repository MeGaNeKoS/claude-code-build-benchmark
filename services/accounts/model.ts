export type AccountId = string
export type AccountRole = "customer" | "agent"
export type EmailAddress = string

export type Account = {
  id: AccountId
  email: EmailAddress
  passwordDigest: string
  role: AccountRole
  createdAt: number
}

export type Actor = {
  accountId: AccountId
  role: AccountRole
}

export type Session = {
  accessToken: string
  expiresAt: number
}
