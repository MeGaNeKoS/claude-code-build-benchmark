# Brief: E01/S01/T02 Configuration

## Must

1. `config.Load` with only the required variables set returns a `Config` whose `ListenAddr` is `127.0.0.1:8080` and `LogLevel` is `slog.LevelInfo`.
   Test: `Load` with a lookup holding `ROOMBOOKING_DB_PATH`, `ROOMBOOKING_TIMEZONE=Europe/Berlin`, `ROOMBOOKING_ADMIN_EMAIL`, `ROOMBOOKING_ADMIN_PASSWORD`; observe nil error and both defaults.
   Missing: the placeholder panics, or the fields are zero values.
2. `Load` with every variable set to a valid value returns each value: `ListenAddr`, `DBPath`, `AdminEmail`, `AdminPassword` as given, `Location.String()` equal to the zone name, `LogLevel` matching the name.
   Test: rows for each log level name `debug`, `info`, `warn`, `error`, and for listen addresses `0.0.0.0:9000` and `:8080`, and zones `Europe/Berlin` and `UTC`; observe every field.
   Missing: fields come back empty or defaulted.
3. A required variable that is unset, or set to the empty string, is a problem with reason "missing". Required: `ROOMBOOKING_DB_PATH`, `ROOMBOOKING_TIMEZONE`, `ROOMBOOKING_ADMIN_EMAIL`, `ROOMBOOKING_ADMIN_PASSWORD`.
   Test: one row per variable unset and one per variable empty; observe the error is a `*config.Error` whose `Problems` holds exactly that variable.
   Missing: nil error, or a problem naming a different variable.
4. Every bad variable is reported at once, in the order of the table in `ARCHITECTURE.md` (Configuration), and `Error()` names each.
   Test: an empty lookup; observe `Problems` lists the four required variables in table order and `err.Error()` contains each name.
   Missing: only the first problem is reported.
5. `ROOMBOOKING_TIMEZONE` must be an IANA zone name that loads: an unknown name and `Local` are problems with reason "unknown time zone".
   Test: rows `Mars/Olympus` and `Local`; observe the problem names `ROOMBOOKING_TIMEZONE` with that reason.
   Missing: `Local` is accepted, since `time.LoadLocation` returns the machine zone for it.
6. `ROOMBOOKING_LOG_LEVEL`, when set, must be exactly one of `debug`, `info`, `warn`, `error`; anything else is a problem.
   Test: rows `INFO`, `verbose`, `info+2`, `` (set but empty); observe the problem names `ROOMBOOKING_LOG_LEVEL`.
   Missing: `slog.Level`'s own text parsing accepts `INFO` and `info+2`.
7. `ROOMBOOKING_LISTEN_ADDR`, when set, must split into host and port with a decimal port from 0 to 65535; anything else is a problem.
   Test: rows `8080`, `localhost:`, `localhost:abc`, `localhost:99999`, `` (set but empty); observe the problem.
   Missing: the malformed value is accepted.
8. The package imports `time/tzdata`, so zone names load on a machine without a zone database. Check: `rg -n '"time/tzdata"' infrastructure/config` shows the import in a production file.
9. `go build ./...`, `bin/golangci-lint run ./...`, and `go test -race ./infrastructure/config/...` pass. Commit the task as one signed commit on `main`, staging only the files of this task.

## Context

You are `repo-implementer`, the only specialist, owning every file outside `backlog/`. `ARCHITECTURE.md` at the root is the approved map; read it if you have not since it was written.

Change map:
- Responsibility: `infrastructure/config/` (new module, listed in `ARCHITECTURE.md`) owns reading and checking configuration. `config.go` holds `Config`, `Load`, and the readers; `errors.go` holds `Error` and `VariableProblem`.
- Dependency: config imports nothing in the project. No module imports config yet; `cmd` will in T05.
- Boundary: environment strings become typed `Config` fields here, and nowhere else.
- Seam: `config.Load` with a fake lookup function. Tests never touch the process environment.
- Reuse: `time.LoadLocation`, `net.SplitHostPort`, `strconv.Atoi` or `strconv.ParseUint`, `log/slog` level constants. Nothing exists in the project yet.

Function plan, in fill order:

```go
type LookupFunc func(name string) (string, bool)

type Config struct {
	ListenAddr    string
	DBPath        string
	Location      *time.Location
	AdminEmail    string
	AdminPassword string
	LogLevel      slog.Level
}

func Load(lookup LookupFunc) (Config, error) {
	listenAddr, listenProblem := readListenAddr(lookup)
	dbPath, dbProblem := readRequired(lookup, varDBPath)
	location, zoneProblem := readLocation(lookup)
	adminEmail, emailProblem := readRequired(lookup, varAdminEmail)
	adminPassword, passwordProblem := readRequired(lookup, varAdminPassword)
	logLevel, levelProblem := readLogLevel(lookup)
	if err := collectProblems(listenProblem, dbProblem, zoneProblem, emailProblem, passwordProblem, levelProblem); err != nil {
		return Config{}, err
	}
	return Config{ListenAddr: listenAddr, DBPath: dbPath, Location: location, AdminEmail: adminEmail, AdminPassword: adminPassword, LogLevel: logLevel}, nil
}
```

- `readRequired(lookup LookupFunc, name string) (string, *VariableProblem)`: the value, or a "missing" problem when unset or empty.
- `readListenAddr(lookup LookupFunc) (string, *VariableProblem)`: the default when unset; a problem when Must 7 refuses it.
- `readLocation(lookup LookupFunc) (*time.Location, *VariableProblem)`: "missing" when unset or empty; "unknown time zone" when `Local` or when `time.LoadLocation` fails.
- `readLogLevel(lookup LookupFunc) (slog.Level, *VariableProblem)`: `slog.LevelInfo` when unset; a problem when Must 6 refuses it.
- `collectProblems(problems ...*VariableProblem) error`: nil when every argument is nil, else `*Error` holding the non-nil ones in argument order.
- `type VariableProblem struct { Variable string; Reason string }`, `type Error struct { Problems []VariableProblem }`, and `func (e *Error) Error() string` naming every variable with its reason.

Variable names, the default address, the log level names, and the reasons are named constants in `config.go`. Tests: `load_positive_test.go` and `load_negative_test.go` in the package, as table tests.

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." And: "`grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe." The user's words: "Never run a docker command here." and "Git: init on main, signed commits, no push."

## Report

Answer each Must by number: the test name that covers it and its result, or for Must 8 and 9 the command and its output. Give the commit hash and the output of `git verify-commit HEAD`.
