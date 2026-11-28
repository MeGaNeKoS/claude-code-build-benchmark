package main

import (
	"net/http"
	"path/filepath"
	"testing"
	"time"
)

func TestBinaryListensAnswersReadyzAndExitsOnInterrupt(t *testing.T) {
	binary := buildServerBinary(t)
	child := startServer(t, binary, testEnvironment(testDatabasePath(t)))

	listening := child.awaitLogLine(t, startupLimit, messageIs("listening"))
	address, _ := listening["addr"].(string)
	if status := getStatus(t, "http://"+address+"/readyz"); status != http.StatusOK {
		t.Fatalf("GET /readyz = %d, want %d", status, http.StatusOK)
	}

	if status := getStatus(t, "http://"+address+"/nope"); status != http.StatusNotFound {
		t.Fatalf("GET /nope = %d, want %d", status, http.StatusNotFound)
	}
	child.awaitLogLine(t, startupLimit, requestRouteIs("unmatched"))

	signalled := time.Now()
	if err := sendInterrupt(child.cmd.Process); err != nil {
		t.Fatalf("deliver interrupt: %v", err)
	}
	if code := child.awaitExit(t, processLimit); code != 0 {
		t.Fatalf("exit code = %d, want 0; stderr: %s", code, child.stderr.String())
	}
	if elapsed := time.Since(signalled); elapsed > interruptExitTime {
		t.Fatalf("exit took %v after the interrupt, want within %v", elapsed, interruptExitTime)
	}
	child.awaitLogLine(t, startupLimit, messageIs("shutdown completed"))
}

func TestBinaryRunsHourlyJobsAtStartupAndStopsThemOnInterrupt(t *testing.T) {
	binary := buildServerBinary(t)
	environment := testEnvironment(testDatabasePath(t))
	environment["ROOMBOOKING_LOG_LEVEL"] = "debug"
	child := startServer(t, binary, environment)

	seen := child.awaitLogLinesUntil(t, startupLimit, func(records []map[string]any) bool {
		return anyRecord(records, jobFinished("expire waiting entries")) &&
			anyRecord(records, jobFinished("purge stale sign in records"))
	})
	signalled := time.Now()
	if err := sendInterrupt(child.cmd.Process); err != nil {
		t.Fatalf("deliver interrupt: %v", err)
	}
	if code := child.awaitExit(t, processLimit); code != 0 {
		t.Fatalf("exit code = %d, want 0; stderr: %s", code, child.stderr.String())
	}
	if elapsed := time.Since(signalled); elapsed > interruptExitTime {
		t.Fatalf("exit took %v after the interrupt, want within %v", elapsed, interruptExitTime)
	}
	for raw := range child.lines {
		seen = append(seen, decodeJSONLine(t, raw))
	}
	if anyRecord(seen, levelIs("ERROR")) {
		t.Fatalf("error record in the output: %v", seen)
	}
}

func jobFinished(name string) func(map[string]any) bool {
	return func(line map[string]any) bool {
		return line["msg"] == "job finished" && line["job"] == name
	}
}

func TestBinaryDatabasePathIsUsed(t *testing.T) {
	binary := buildServerBinary(t)
	dbPath := testDatabasePath(t)
	child := startServer(t, binary, testEnvironment(dbPath))

	child.awaitLogLine(t, startupLimit, messageIs("listening"))
	if err := sendInterrupt(child.cmd.Process); err != nil {
		t.Fatalf("deliver interrupt: %v", err)
	}
	child.awaitExit(t, processLimit)
	if matches, _ := filepath.Glob(dbPath + "*"); len(matches) == 0 {
		t.Fatalf("no database file created at %s", dbPath)
	}
}
