package harness

import (
	"context"
	"log/slog"
	"net/http/httptest"
	"path/filepath"
	"testing"

	_ "time/tzdata"

	"roombooking/app"
	"roombooking/infrastructure/config"
)

const (
	DBPathVariable   = "ROOMBOOKING_DB_PATH"
	TimezoneVariable = "ROOMBOOKING_TIMEZONE"
	AdminEmail       = "admin@example.test"
	AdminPassword    = "correct-horse-battery-staple"
	defaultTimezone  = "Europe/Berlin"
	databaseFileName = "roombooking.db"
)

type Options struct {
	DBPath        string
	AdminPassword string
}

type Instance struct {
	URL     string
	DBPath  string
	Program *app.Program
	Clock   *Clock
	Logs    *LogBuffer
}

func Environment(dbPath string) map[string]string {
	return map[string]string{
		DBPathVariable:               dbPath,
		TimezoneVariable:             defaultTimezone,
		config.AdminEmailVariable:    AdminEmail,
		config.AdminPasswordVariable: AdminPassword,
	}
}

func Lookup(env map[string]string) config.LookupFunc {
	return func(name string) (string, bool) {
		value, ok := env[name]
		return value, ok
	}
}

func Start(t *testing.T, options Options) *Instance {
	t.Helper()
	dbPath := options.DBPath
	if dbPath == "" {
		dbPath = filepath.Join(t.TempDir(), databaseFileName)
	}
	env := Environment(dbPath)
	if options.AdminPassword != "" {
		env[config.AdminPasswordVariable] = options.AdminPassword
	}
	cfg, err := config.Load(Lookup(env))
	if err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	clock := NewClock()
	logs := NewLogBuffer()
	logger := slog.New(slog.NewJSONHandler(logs, nil))
	program, err := app.Build(context.Background(), cfg, logger, app.Clock{Now: clock.Now, After: clock.After})
	if err != nil {
		t.Fatalf("app.Build: %v", err)
	}
	server := httptest.NewServer(program.Server.Handler)
	t.Cleanup(func() {
		server.Close()
		if err := program.Close(); err != nil {
			t.Errorf("program.Close: %v", err)
		}
	})
	return &Instance{URL: server.URL, DBPath: dbPath, Program: program, Clock: clock, Logs: logs}
}
