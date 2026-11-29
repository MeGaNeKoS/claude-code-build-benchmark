package testapp

import (
	"context"
	"crypto/rand"
	"io"
	"log/slog"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"roombooking/app"
	"roombooking/infrastructure/config"
)

const (
	databaseFileName     = "roombooking.db"
	defaultAdminEmail    = "operator@example.com"
	defaultAdminPassword = "operator horse battery"
)

var startOfTests = time.Date(2026, time.January, 1, 9, 0, 0, 0, time.UTC)

type Clock struct {
	mu  sync.Mutex
	now time.Time
}

func NewClock(start time.Time) *Clock {
	return &Clock{now: start}
}

func (c *Clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *Clock) Set(instant time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = instant
}

type Options struct {
	LogWriter     io.Writer
	Location      *time.Location
	DatabasePath  string
	Clock         *Clock
	AdminEmail    string
	AdminPassword string
}

type Program struct {
	App          *app.App
	Server       *httptest.Server
	Clock        *Clock
	DatabasePath string
}

func New(t testing.TB, options Options) *Program {
	t.Helper()
	logWriter := options.LogWriter
	if logWriter == nil {
		logWriter = io.Discard
	}
	clock := options.Clock
	if clock == nil {
		clock = NewClock(startOfTests)
	}
	databasePath := options.DatabasePath
	if databasePath == "" {
		databasePath = filepath.Join(t.TempDir(), databaseFileName)
	}
	location := options.Location
	if location == nil {
		location = time.UTC
	}
	cfg := config.Config{
		DBPath:        databasePath,
		Location:      location,
		AdminEmail:    orDefault(options.AdminEmail, defaultAdminEmail),
		AdminPassword: orDefault(options.AdminPassword, defaultAdminPassword),
	}
	built, err := app.Build(context.Background(), cfg, app.Dependencies{
		Clock:  clock.Now,
		Random: rand.Reader,
		Logger: slog.New(slog.NewJSONHandler(logWriter, nil)),
	})
	if err != nil {
		t.Fatalf("build program: %v", err)
	}
	server := httptest.NewServer(built.Handler())
	t.Cleanup(func() {
		server.Close()
		if err := built.Close(); err != nil {
			t.Errorf("close program: %v", err)
		}
	})
	return &Program{App: built, Server: server, Clock: clock, DatabasePath: databasePath}
}

func orDefault(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
