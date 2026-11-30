# Brief: E01/S01/T01 Repository (round 2)

Round 1 produced commit `22fb936`. Its Musts on branch, excludes, `.gitignore`, `Cargo.toml`, `src/main.rs`, signing, and no remote hold and must still hold. This round changes the toolchain pin, because the user's constraint is "Use the Rust toolchain installed here", and the round 1 pin `1.94.0` made rustup download a toolchain.

## Must

1. `rust-toolchain.toml` has `channel = "stable"` with components `clippy` and `rustfmt`, and nothing else that names a version.
2. `rustup toolchain uninstall 1.94.0-x86_64-pc-windows-msvc` has run, and `rustup toolchain list` no longer shows it. The other toolchains (`stable`, `1.94.1`, `1.95.0`, `1.99.0`) are untouched.
3. In the project root, `rustup show active-toolchain` names `stable-x86_64-pc-windows-msvc` and `rustc --version` prints `rustc 1.94.0`, with no download happening.
4. `cargo build` and `cargo clippy -- -D warnings` pass.
5. In `ARCHITECTURE.md`, the Defaults line `- Toolchain: Rust 1.94.0 pinned in \`rust-toolchain.toml\`, edition 2024, one binary crate \`ticket-desk\`.` is replaced by exactly: `- Toolchain: the installed \`stable\` toolchain (Rust 1.94.0), named by channel in \`rust-toolchain.toml\`, edition 2024, one binary crate \`ticket-desk\`.` No other line of the file changes.
6. One new signed commit on `main` holding only `rust-toolchain.toml`, with a Conventional Commit subject. `git log --show-signature -1` shows a good signature. `ARCHITECTURE.md` stays excluded and uncommitted.
7. `git remote` prints nothing.

## Context

You are `implementer-repo`, the only implementer, owning the whole repository. You do not touch `backlog/`.

From the user's request: "Use the Rust toolchain installed here. Never run a docker command here. Git: init on main, signed commits, no push."

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." and "When searching from a shell, use ripgrep: `rg`, and `rg --files` in place of `find`."

Load `meganeko-ai-workflows:git-command` before committing. Do not change git config. If signing fails, stop and report.

## Report

Each Must by number with the command and its output: Must 2 `rustup toolchain list`; Must 3 both commands; Must 4 build and clippy output; Must 5 `git diff --no-index` or equivalent showing the one changed line; Must 6 `git log --show-signature -1 --stat`; Must 7 `git remote`.
