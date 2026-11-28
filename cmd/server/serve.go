package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	"roombooking/server/rest"
)

const shutdownGrace = 20 * time.Second

type serving struct {
	server    *http.Server
	listener  net.Listener
	readiness *rest.Readiness
	logger    *slog.Logger
	grace     time.Duration
}

func (s serving) untilStopped(ctx context.Context) error {
	s.logger.Info("listening", "addr", s.listener.Addr().String())
	served := make(chan error, 1)
	go func() { served <- s.server.Serve(s.listener) }()
	select {
	case err := <-served:
		return err
	case <-ctx.Done():
	}
	s.readiness.StartDraining()
	return s.shutDown(served)
}

func (s serving) shutDown(served <-chan error) error {
	ctx, cancel := context.WithTimeout(context.Background(), s.grace)
	defer cancel()
	if err := s.server.Shutdown(ctx); err != nil {
		graceErr := fmt.Errorf("grace period of %v exceeded: %w", s.grace, err)
		closeErr := s.server.Close()
		if serveErr := <-served; !errors.Is(serveErr, http.ErrServerClosed) {
			return errors.Join(graceErr, closeErr, serveErr)
		}
		return errors.Join(graceErr, closeErr)
	}
	if err := <-served; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	s.logger.Info("shutdown completed")
	return nil
}
