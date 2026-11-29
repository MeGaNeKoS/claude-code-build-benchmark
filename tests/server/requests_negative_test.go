package server

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"roombooking/server/rest"
	"roombooking/tests/testapp"
)

const (
	declaredOversizeLength = 65537
	observationLimit       = 7 * time.Second
	problemNotFound        = "not_found"
	problemMethodNotAllow  = "method_not_allowed"
	problemPayloadTooLarge = "payload_too_large"
)

type unmatchedRequestRow struct {
	name       string
	method     string
	path       string
	status     int
	code       string
	allowMatch string
}

func TestUnmatchedRequestsAnswerProblems(t *testing.T) {
	t.Parallel()
	rows := []unmatchedRequestRow{
		{name: "unknown path", method: http.MethodGet, path: "/no-such-route", status: http.StatusNotFound, code: problemNotFound},
		{name: "wrong method on known path", method: http.MethodPost, path: "/healthz", status: http.StatusMethodNotAllowed, code: problemMethodNotAllow, allowMatch: http.MethodGet},
	}
	program := testapp.New(t, testapp.Options{})

	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()
			got := send(t, row.method, program.Server.URL+row.path)

			if got.status != row.status {
				t.Fatalf("status = %d, want %d", got.status, row.status)
			}
			if got.contentType != problemJSONContentType {
				t.Errorf("Content-Type = %q, want %q", got.contentType, problemJSONContentType)
			}
			if !strings.Contains(got.allow, row.allowMatch) {
				t.Errorf("Allow = %q, want it to list %q", got.allow, row.allowMatch)
			}
			assertProblemShape(t, got, row.status, row.code)
		})
	}
}

func TestDeclaredOversizedBodyAnswers413WhileBodyIsOpen(t *testing.T) {
	t.Parallel()
	program := testapp.New(t, testapp.Options{})
	ctx, cancel := context.WithTimeout(context.Background(), observationLimit)
	defer cancel()
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", strings.TrimPrefix(program.Server.URL, "http://"))
	if err != nil {
		t.Fatalf("dial server: %v", err)
	}
	t.Cleanup(func() {
		if err := conn.Close(); err != nil {
			t.Errorf("close connection: %v", err)
		}
	})
	head := fmt.Sprintf("POST /healthz HTTP/1.1\r\nHost: localhost\r\nContent-Length: %d\r\n\r\nabc", declaredOversizeLength)
	if _, err := conn.Write([]byte(head)); err != nil {
		t.Fatalf("write request head: %v", err)
	}
	if err := conn.SetReadDeadline(time.Now().Add(observationLimit)); err != nil {
		t.Fatalf("set read deadline: %v", err)
	}

	response, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err != nil {
		t.Fatalf("read response while the body is open: %v", err)
	}
	defer func() {
		if err := response.Body.Close(); err != nil {
			t.Errorf("close response body: %v", err)
		}
	}()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read response body: %v", err)
	}
	got := reply{status: response.StatusCode, contentType: response.Header.Get("Content-Type"), requestID: response.Header.Get("X-Request-ID"), body: body}

	if got.status != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want %d", got.status, http.StatusRequestEntityTooLarge)
	}
	assertProblemShape(t, got, http.StatusRequestEntityTooLarge, problemPayloadTooLarge)
}

func TestHeaderlessConnectionIsClosedWithinReadHeaderTimeout(t *testing.T) {
	t.Parallel()
	program := testapp.New(t, testapp.Options{})
	server := rest.NewServer(program.App.Handler(), slog.New(slog.NewJSONHandler(io.Discard, nil)))
	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", validListenAddress)
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	serveDone := make(chan error, 1)
	go func() {
		serveDone <- server.Serve(listener)
	}()
	t.Cleanup(func() {
		if err := server.Close(); err != nil {
			t.Errorf("close server: %v", err)
		}
		if err := <-serveDone; !errors.Is(err, http.ErrServerClosed) {
			t.Errorf("serve returned %v, want %v", err, http.ErrServerClosed)
		}
	})

	ctx, cancel := context.WithTimeout(context.Background(), observationLimit)
	defer cancel()
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", listener.Addr().String())
	if err != nil {
		t.Fatalf("dial server: %v", err)
	}
	t.Cleanup(func() {
		if err := conn.Close(); err != nil {
			t.Errorf("close connection: %v", err)
		}
	})
	if _, err := conn.Write([]byte("GET /healthz HTTP/1.1\r\n")); err != nil {
		t.Fatalf("write partial request: %v", err)
	}
	if err := conn.SetReadDeadline(time.Now().Add(observationLimit)); err != nil {
		t.Fatalf("set read deadline: %v", err)
	}

	if _, err := io.ReadAll(conn); errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatalf("server kept the connection open past %s", observationLimit)
	}
}

func send(t *testing.T, method, url string) reply {
	t.Helper()
	request, err := http.NewRequestWithContext(context.Background(), method, url, nil)
	if err != nil {
		t.Fatalf("build %s %s: %v", method, url, err)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	defer func() {
		if err := response.Body.Close(); err != nil {
			t.Errorf("close response body: %v", err)
		}
	}()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read body of %s %s: %v", method, url, err)
	}
	return reply{
		status:      response.StatusCode,
		contentType: response.Header.Get("Content-Type"),
		requestID:   response.Header.Get("X-Request-ID"),
		allow:       response.Header.Get("Allow"),
		body:        body,
	}
}

func assertProblemShape(t *testing.T, got reply, status int, code string) {
	t.Helper()
	var problem struct {
		Type      string            `json:"type"`
		Title     string            `json:"title"`
		Status    int               `json:"status"`
		Detail    string            `json:"detail"`
		Instance  string            `json:"instance"`
		Code      string            `json:"code"`
		RequestID string            `json:"request_id"`
		Errors    []json.RawMessage `json:"errors"`
	}
	if err := json.Unmarshal(got.body, &problem); err != nil {
		t.Fatalf("decode problem body %s: %v", got.body, err)
	}
	if problem.Type != "urn:roombooking:problem:"+strings.ReplaceAll(code, "_", "-") {
		t.Errorf("type = %q, want the urn for %q", problem.Type, code)
	}
	if problem.Title == "" || problem.Detail == "" {
		t.Errorf("problem misses title or detail: %s", got.body)
	}
	if problem.Status != status {
		t.Errorf("problem status = %d, want %d", problem.Status, status)
	}
	if problem.Code != code {
		t.Errorf("problem code = %q, want %q", problem.Code, code)
	}
	if problem.RequestID == "" || problem.RequestID != got.requestID || problem.Instance != "/problems/"+problem.RequestID {
		t.Errorf("problem request_id %q, instance %q, X-Request-ID %q do not agree", problem.RequestID, problem.Instance, got.requestID)
	}
	if problem.Errors == nil || len(problem.Errors) != 0 {
		t.Errorf("problem errors = %s, want an empty array", got.body)
	}
}
