---
status: done
owner: service-implementer
---

# Repository and toolchain

## Done when

- `git rev-parse --abbrev-ref HEAD` prints `main`; `git remote` prints nothing.
- `.git/info/exclude` lists `backlog/`, `ARCHITECTURE.md`, and `.claude/contract.md`; `git status --short` shows none of them.
- `.gitignore` lists `node_modules/`, `dist/`, `data/`, `.env`.
- `ARCHITECTURE.md` at the root holds the approved draft from `backlog/ARCHITECTURE.draft.md`.
- `npm ci`, `npm run build`, and `npm run lint` all exit 0 on a `src/main.ts` that only exits; `tsconfig.json` has `strict` on and emits ESM to `dist/`.
- `npm ls --depth=0` lists every runtime library in the architecture document's Libraries table and no other runtime dependency, with `better-sqlite3` at 12.11.1; dev dependencies are the build, lint, and type packages only.
- `git log --show-signature -1` shows a good signature on a Conventional Commit.

## Notes

The git config here has `commit.gpgsign=true` and `user.signingkey` set; `init.defaultBranch` is `master`, so the branch is named at init. No docker command is run.
