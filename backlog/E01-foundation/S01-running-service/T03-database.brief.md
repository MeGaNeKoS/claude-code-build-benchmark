# Brief: E01/S01/T03 Database

## Must

1. `sqlite.Open(ctx, path)` creates or opens the SQLite file at `path`, applies every pending migration from the `migrations` package, and returns a `*sql.DB` using the `modernc.org/sqlite` driver.
   Test: `Open` on a path in `t.TempDir()`; observe nil error, the file exists, and `PRAGMA journal_mode` answers `wal`.
   Missing: the placeholder panics, or no file is created.
2. Every connection the pool hands out has foreign keys on and a busy timeout of 5000 ms, not only the first.
   Test: after `Open`, take three connections at once with `db.Conn`, and on each query `PRAGMA foreign_keys` and `PRAGMA busy_timeout`; observe `1` and `5000` on all three.
   Missing: a setting applied by one `Exec` after opening shows only on one connection.
3. A transaction begun with `db.BeginTx` takes the write lock when it begins. While one is open, a second `BeginTx` on another connection waits until the first commits, then succeeds.
   Test: create a table with `Exec`; begin tx1 and insert a row; start a goroutine that begins tx2 and reports through a channel; observe tx2 has not begun after tx1's insert (it reports nothing within 200 ms); commit tx1; observe tx2 begins within 5 s, sees tx1's row with a `SELECT count(*)`, and commits. Every wait is bounded and fails the test when it runs out.
   Missing: with the driver's default deferred transactions, tx2 begins at once.
4. Opening an already migrated file again applies nothing and succeeds.
   Test: `Open`, close, `Open` again on the same path; observe nil error and the same goose version both times.
   Missing: a second run fails on an existing table.
5. A migration that fails leaves none of its own changes, the error is returned, and the database is closed.
   Test: call the internal `openMigrated` with an `fstest.MapFS` holding `00001_a.sql` (creates table `a`) and `00002_b.sql` (creates table `b`, then a statement with a syntax error); observe a non-nil error, then open the file directly and see table `a` present and table `b` absent.
   Missing: table `b` exists, or the error is swallowed.
6. A path that cannot be opened as a database file (an existing directory) returns an error and leaves no open pool.
   Test: `Open` on `t.TempDir()` itself; observe a non-nil error.
   Missing: nil error with a pool that fails later.
7. A path holding a space and a `#` opens the file at exactly that path; the path is put into the driver's data source name with `net/url`, never joined by hand.
   Test: rows for directories named `a b` and `c#d` under `t.TempDir()`; after `Open`, observe the file exists at the given path and nowhere else in the temp dir (list it with `os.ReadDir`).
   Missing: a hand-joined name cuts the path at `#`.
8. With no migration files in the package yet, `Open` succeeds. In this task `migrations.Files` is a zero value `embed.FS` with no `//go:embed` directive, since a `*.sql` pattern with no matching file does not build; the first task that adds a `.sql` file adds the directive.
   Check: the Must 1 test passes with the folder holding no `.sql` file.
9. `go build ./...`, `bin/golangci-lint run ./...`, `go test -race ./infrastructure/sqlite/... ./migrations/...` pass. Commit the task as one signed commit on `main`, staging only this task's files, with `modernc.org/sqlite` and `github.com/pressly/goose/v3` added to `go.mod` and `go.sum`.

## Context

You are `repo-implementer`, the only specialist, owning every file outside `backlog/`. `ARCHITECTURE.md` at the root is the approved map. Skill files are on disk under `C:\Users\MeGaNeKo\.claude-kokage\plugins\cache\meganeko-workflows\meganeko-ai-workflows\3737eac1611d\plugins\meganeko-ai-workflows\skills\`; besides the coder card, read `coding-practices\references\areas\backend\what-breaks.md` (A Store, A Duty Owed On Every Exit).

Change map:
- Responsibility: `infrastructure/sqlite/` (module in `ARCHITECTURE.md`) owns opening the database, connection settings, and running migrations. `migrations/` owns the embedded SQL files. Product tables are added later by their store tasks; this task adds none.
- Dependency: `sqlite -> migrations`, nothing else in the project. `migrations` imports nothing in the project.
- Boundary: the file path becomes a data source name inside `sqlite`, through `net/url`.
- Seam: `sqlite.Open`; the failing migration case through the unexported `openMigrated` with an `fs.FS`, from a test inside the package.
- Reuse: `database/sql`, the `modernc.org/sqlite` driver and its data source name settings, goose with an `fs.FS` source, `testing/fstest.MapFS`. Readiness later calls `db.PingContext`; add no ping function.

Function plan, in fill order:

```go
func Open(ctx context.Context, path string) (*sql.DB, error) {
	return openMigrated(ctx, path, migrations.Files)
}

func openMigrated(ctx context.Context, path string, migrationFiles fs.FS) (*sql.DB, error) {
	db, err := openConnections(ctx, path)
	if err != nil {
		return nil, err
	}
	if err := applyMigrations(ctx, db, migrationFiles); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	return db, nil
}
```

- `openConnections(ctx context.Context, path string) (*sql.DB, error)`: builds the data source name with `dataSourceName`, opens the pool, and pings it once so a bad path fails here; on a failed ping it closes the pool and returns the error.
- `dataSourceName(path string) string`: the path and the settings of Musts 1 to 3 (WAL, foreign keys, busy timeout, write lock at begin) built with `net/url`. How the driver spells each setting is yours to find in its documentation or source and confirm by the tests.
- `applyMigrations(ctx context.Context, db *sql.DB, migrationFiles fs.FS) error`: runs every pending goose migration, SQLite dialect, from `migrationFiles`; each migration in its own transaction.
- `migrations.Files`: an exported `embed.FS`, zero valued in this task (Must 8).

The busy timeout and journal mode are named constants in `sqlite`. Tests: `open_positive_test.go` and `open_negative_test.go` in `infrastructure/sqlite`.

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." And: "`grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe." The user's words: "Libraries: modernc.org/sqlite, goose, and the standard library for the rest." "Never run a docker command here." "Git: init on main, signed commits, no push."

## Report

Answer each Must by number with the test name and its result, or the command and its output. Name the driver settings you used and where you confirmed their spelling. Give the commit hash and the output of `git verify-commit HEAD`.
