import { cp } from "node:fs/promises"

await cp("migrations", "dist/migrations", { recursive: true })
