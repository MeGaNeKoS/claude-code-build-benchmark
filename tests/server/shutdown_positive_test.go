package server

import (
	"context"
	"net"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"roombooking/tests/testapp"
)

const (
	stoppedMessage      = "stopped"
	shuttingDownProblem = "not_ready"
	shutdownTestLimit   = 20 * time.Second
)

func TestInterruptStopsBinaryCleanly(t *testing.T) {
	server := testapp.StartBinary(t, environmentList(environmentFor(t)))
	address := strings.TrimPrefix(server.BaseURL, "http://")
	if got := get(t, server.BaseURL+"/healthz"); got.status != http.StatusOK || string(got.body) != healthzBody {
		t.Fatalf("healthz before interrupt = %d %s, want %d %s", got.status, got.body, http.StatusOK, healthzBody)
	}

	server.Interrupt(t)

	exit := server.WaitExit(t)
	if exit.Code != 0 {
		t.Errorf("exit code = %d, want 0; stderr: %s", exit.Code, exit.Stderr)
	}
	if !slices.Contains(exit.Messages, stoppedMessage) {
		t.Errorf("stdout messages = %v, want %q among them", exit.Messages, stoppedMessage)
	}
	if !dialFails(t, address) {
		t.Errorf("a new connection to %s was accepted after exit", address)
	}
}

type readinessRow struct {
	name          string
	beginShutdown bool
	status        int
	code          string
}

func TestReadinessAnswersNotReadyOnlyAfterShutdownBegins(t *testing.T) {
	t.Parallel()
	rows := []readinessRow{
		{name: "shutdown begun", beginShutdown: true, status: http.StatusServiceUnavailable, code: shuttingDownProblem},
		{name: "shutdown not begun", beginShutdown: false, status: http.StatusOK},
	}

	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()
			program := testapp.New(t, testapp.Options{})
			if row.beginShutdown {
				program.App.BeginShutdown()
			}

			got := get(t, program.Server.URL+"/readyz")

			if got.status != row.status {
				t.Fatalf("status = %d, want %d", got.status, row.status)
			}
			if row.code == "" {
				return
			}
			assertProblemShape(t, got, row.status, row.code)
		})
	}
}

func dialFails(t *testing.T, address string) bool {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), shutdownTestLimit)
	defer cancel()
	connection, err := (&net.Dialer{}).DialContext(ctx, "tcp", address)
	if err != nil {
		return true
	}
	if err := connection.Close(); err != nil {
		t.Errorf("close probe connection: %v", err)
	}
	return false
}
