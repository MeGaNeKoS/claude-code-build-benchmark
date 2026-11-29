package server

import (
	"context"
	"crypto/rand"
	"database/sql"
	"io"
	"log/slog"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"roombooking/app"
	"roombooking/infrastructure/config"
	"roombooking/tests/testapp"

	_ "modernc.org/sqlite"
)

const (
	gooseVersionTable   = "goose_db_version"
	baselineMigrationID = 1
	readyStatusBody     = `{"status":"ready"}`
	goRootVariable      = "GOROOT"
)

func TestStartupLoadsConfiguredZoneWithoutSystemZoneDatabase(t *testing.T) {
	t.Parallel()
	vars := environmentFor(t)
	vars[goRootVariable] = t.TempDir()
	server := testapp.StartBinary(t, environmentList(vars))

	got := get(t, server.BaseURL+"/readyz")

	if got.status != http.StatusOK {
		t.Fatalf("GET /readyz status = %d, want %d", got.status, http.StatusOK)
	}
	if string(got.body) != readyStatusBody {
		t.Errorf("GET /readyz body = %s, want %s", got.body, readyStatusBody)
	}
}

func TestBuildTwiceAppliesBaselineMigrationOnce(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "roombooking.db")
	cfg := config.Config{DBPath: path, AdminEmail: validAdminEmail, AdminPassword: validAdminPassword}

	buildAndClose(t, cfg)
	versionRowsAfterFirstBuild := gooseVersionRowCount(t, path)
	if !baselineMigrationApplied(t, path) {
		t.Fatalf("first build did not record migration %d as applied", baselineMigrationID)
	}

	buildAndClose(t, cfg)
	versionRowsAfterSecondBuild := gooseVersionRowCount(t, path)

	if versionRowsAfterSecondBuild != versionRowsAfterFirstBuild {
		t.Errorf("goose version rows after second build = %d, want %d", versionRowsAfterSecondBuild, versionRowsAfterFirstBuild)
	}
}

func buildAndClose(t testing.TB, cfg config.Config) {
	t.Helper()
	built, err := app.Build(context.Background(), cfg, app.Dependencies{
		Clock:  time.Now,
		Random: rand.Reader,
		Logger: slog.New(slog.NewJSONHandler(io.Discard, nil)),
	})
	if err != nil {
		t.Fatalf("app.Build: %v", err)
	}
	if err := built.Close(); err != nil {
		t.Fatalf("close built program: %v", err)
	}
}

func gooseVersionRowCount(t testing.TB, path string) int {
	t.Helper()
	db := openFileDirectly(t, path)
	var rows int
	if err := db.QueryRowContext(context.Background(), "SELECT COUNT(*) FROM "+gooseVersionTable).Scan(&rows); err != nil {
		t.Fatalf("count %s rows: %v", gooseVersionTable, err)
	}
	return rows
}

func baselineMigrationApplied(t testing.TB, path string) bool {
	t.Helper()
	db := openFileDirectly(t, path)
	var applied int
	err := db.QueryRowContext(
		context.Background(),
		"SELECT COUNT(*) FROM "+gooseVersionTable+" WHERE version_id = ? AND is_applied = 1",
		baselineMigrationID,
	).Scan(&applied)
	if err != nil {
		t.Fatalf("read applied migration %d: %v", baselineMigrationID, err)
	}
	return applied == 1
}

func openFileDirectly(t testing.TB, path string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close %s: %v", path, err)
		}
	})
	return db
}
