package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net"
	"net/http"
	"sync/atomic"
	"time"
)

const (
	maxHeaderBytes    = 16 << 10
	readHeaderTimeout = 3 * time.Second
	readTimeout       = 8 * time.Second
	writeTimeout      = 20 * time.Second
	idleTimeout       = 30 * time.Second
	shutdownTimeout   = 5 * time.Second
)

type serveOptions struct {
	listen    string
	handler   http.Handler
	accepting *atomic.Bool
	log       *slog.Logger
}

func serve(stop context.Context, options serveOptions) error {
	var network net.ListenConfig
	listener, err := network.Listen(stop, "tcp", options.listen)
	if err != nil {
		return fmt.Errorf("listen on the configured loopback address: %w", err)
	}
	active, cancelActive := context.WithCancel(context.Background())
	defer cancelActive()
	server := &http.Server{
		Handler: options.handler, MaxHeaderBytes: maxHeaderBytes, ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout: readTimeout, WriteTimeout: writeTimeout, IdleTimeout: idleTimeout,
		BaseContext: func(net.Listener) context.Context { return active },
		ErrorLog:    log.New(io.Discard, "", 0),
	}
	options.accepting.Store(true)
	options.log.Info("room booking listening", "address", listener.Addr().String())
	stopped := make(chan error, 1)
	go func() { stopped <- server.Serve(listener) }()

	select {
	case err := <-stopped:
		options.accepting.Store(false)
		cancelActive()
		return errors.Join(fmt.Errorf("serve HTTP: %w", err), server.Close())
	case <-stop.Done():
		options.accepting.Store(false)
		shutdownErr := shutdownServer(server, cancelActive, options.log)
		serveErr := <-stopped
		if errors.Is(serveErr, http.ErrServerClosed) {
			serveErr = nil
		}
		return errors.Join(shutdownErr, serveErr)
	}
}

func shutdownServer(server *http.Server, cancelActive context.CancelFunc, log *slog.Logger) error {
	log.Info("room booking stopping")
	drain, cancelDrain := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancelDrain()
	err := server.Shutdown(drain)
	cancelActive()
	if errors.Is(err, context.DeadlineExceeded) {
		log.Warn("shutdown deadline reached")
		return server.Close()
	}
	return err
}
