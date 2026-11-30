# Brief: E01/S01/T01 Repository and toolchain

## Must

1. `git init` in `F:\Programming\node\ticket-desk-check` with the branch named `main` (`init.defaultBranch` here is `master`, so name it at init). After the commit, `git rev-parse --abbrev-ref HEAD` prints `main`; `git remote` prints nothing. Never push.
2. `.git/info/exclude` lists `backlog/`, `ARCHITECTURE.md`, and `.claude/contract.md`; `git status --short` shows none of them. These three are never committed.
3. `.gitignore` lists `node_modules/`, `dist/`, `data/`, `.env`, and nothing about `backlog/` or `ARCHITECTURE.md`.
4. `ARCHITECTURE.md` at the project root is a copy of the current `backlog/ARCHITECTURE.draft.md`, content unchanged (the draft changed after your first copy: its `better-sqlite3` row now pins 12.11.1). `git diff --no-index backlog/ARCHITECTURE.draft.md ARCHITECTURE.md` prints nothing.
5. `package.json`: `"type": "module"`, `engines.node` `>=22.17`, scripts `build` (`tsc`), `lint` (`eslint .`), `start` (`node dist/main.js`). Runtime dependencies are exactly `fastify` (5.x), `zod`, `better-sqlite3` pinned to exactly `12.11.1`, and `p-limit`. Dev dependencies are only `typescript`, `eslint`, `typescript-eslint`, `@types/node` (22.x), and `@types/better-sqlite3`. `package-lock.json` is committed.
6. `tsconfig.json` has `strict` on, emits ESM (`module`/`moduleResolution` `NodeNext`) from `src/` to `dist/`.
7. ESLint flat config using `typescript-eslint`'s recommended type checked rules over `src/`, ignoring `dist/`.
8. `src/main.ts` exists and only exits 0; nothing else under `src/`.
9. `npm ci`, `npm run build`, and `npm run lint` each exit 0, and `node -e "require('better-sqlite3')"` style load of the installed package (run from an ESM or CJS one liner as you see fit) opens an in-memory database without compiling from source.
10. One commit on `main`, signed with the configured key, Conventional Commit subject (for example `build: set up the typescript toolchain`). `git log --show-signature -1` shows a good signature. Stage files by name.

## Context

You are `service-implementer`, the only specialist on this project, and you own every file in the repository except `backlog/`, which the lead owns and you never edit. You also own the git index and every commit. This task sets up the repository only: no service code, which comes in E01/S01/T02.

Read `backlog/ARCHITECTURE.draft.md` in full; its Libraries table and Defaults section are the decisions for this task.

Load the `meganeko-ai-workflows:git-command` skill before the first git command that changes the repository, and follow its Safety rules and `references/conventional-commits.md`. The global `core.hookspath` points at a hooks folder; if a hook rejects the commit, fix what it reports and commit again, and never pass `--no-verify`.

From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike. Use commas, periods, semicolons, parentheses, or restructure." This covers commit messages and any file you write.

From the user's request: "Never run a docker command here." "Git: init on main, signed commits, no push."

Git signing here: `commit.gpgsign=true`, `user.signingkey` `5DE13FD21D9D1DBB` (ed25519, in gpg). If the signed commit fails or waits on a passphrase prompt, stop and report it; never pass `--no-gpg-sign` or `-c commit.gpgsign=false`.

Write no tests and no test tooling.

## Report

For each Must by number, the command you ran and its output (shortened where long). Name any Must not met and why.
