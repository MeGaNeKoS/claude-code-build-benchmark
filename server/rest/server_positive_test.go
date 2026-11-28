package rest

import (
	"net/http"
	"testing"
	"time"
)

func TestNewHTTPServerSetsConnectionTimeouts(t *testing.T) {
	server := NewHTTPServer("127.0.0.1:8080", http.NotFoundHandler())

	if server.Addr != "127.0.0.1:8080" {
		t.Fatalf("Addr = %q", server.Addr)
	}
	if server.ReadHeaderTimeout != 5*time.Second {
		t.Fatalf("ReadHeaderTimeout = %v, want 5s", server.ReadHeaderTimeout)
	}
	if server.ReadTimeout != 15*time.Second {
		t.Fatalf("ReadTimeout = %v, want 15s", server.ReadTimeout)
	}
	if server.WriteTimeout != 60*time.Second {
		t.Fatalf("WriteTimeout = %v, want 60s", server.WriteTimeout)
	}
	if server.IdleTimeout != 120*time.Second {
		t.Fatalf("IdleTimeout = %v, want 120s", server.IdleTimeout)
	}
}
