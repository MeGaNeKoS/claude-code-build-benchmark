package main

import (
	"errors"
	"io/fs"
	"os"
	"strings"
	"testing"
)

func TestBinaryRefusesMissingRequiredVariable(t *testing.T) {
	binary := buildServerBinary(t)
	dbPath := testDatabasePath(t)
	environment := testEnvironment(dbPath)
	delete(environment, "ROOMBOOKING_TIMEZONE")
	child := startServer(t, binary, environment)

	if code := child.awaitExit(t, processLimit); code == 0 {
		t.Fatal("exit code 0 with a required variable missing")
	}
	if !strings.Contains(child.stderr.String(), "ROOMBOOKING_TIMEZONE") {
		t.Fatalf("stderr does not name the variable: %q", child.stderr.String())
	}
	if _, err := os.Stat(dbPath); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("database file exists after a refused start: %v", err)
	}
}

func TestBinaryRefusesDatabasePathThatIsADirectory(t *testing.T) {
	binary := buildServerBinary(t)
	child := startServer(t, binary, testEnvironment(t.TempDir()))

	if code := child.awaitExit(t, processLimit); code == 0 {
		t.Fatal("exit code 0 with the database path as a directory")
	}
	child.awaitLogLine(t, startupLimit, levelIs("ERROR"))
}
