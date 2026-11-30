---
status: done
owner: implementer-repo
---

# T01 Repository

## Done when

- `git rev-parse --abbrev-ref HEAD` prints `main`.
- `.git/info/exclude` lists `backlog/`, `ARCHITECTURE.md`, and `.claude/contract.md`; `.gitignore` does not list them, and `git status` shows none of them.
- `rust-toolchain.toml` pins channel `stable`, the installed toolchain (1.94.0), no other toolchain was downloaded for the project, and `cargo build` and `cargo clippy` pass with it on an empty binary crate named `ticket-desk`.
- `ARCHITECTURE.md` exists at the root with the approved content.
- `git log --show-signature` shows a good signature on the first commit.
- `git remote` prints nothing.

## Notes

Signing uses the global git config: `commit.gpgsign true`, key `5DE13FD21D9D1DBB`, program `C:\Program Files (x86)\GnuPG\bin\gpg.exe`. The key expires 2026-12-31. `init.defaultBranch` is not set, so the branch is named at init.
