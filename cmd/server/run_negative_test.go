package main

import (
	"context"
	"io"
	"net"
	"testing"
)

func TestRunReturnsErrorWhenListenAddressIsInUse(t *testing.T) {
	holder, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("hold address: %v", err)
	}
	t.Cleanup(func() { _ = holder.Close() })
	environment := testEnvironment(testDatabasePath(t))
	environment["ROOMBOOKING_LISTEN_ADDR"] = holder.Addr().String()
	ctx, cancel := context.WithTimeout(context.Background(), startupLimit)
	defer cancel()

	if err := run(ctx, lookupIn(environment), io.Discard); err == nil {
		t.Fatal("run returned nil with the listen address in use")
	}
}
