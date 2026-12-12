package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/pkgshed/diskbench/internal/viewer"
)

// ServeCmd serves the viewer page over HTTP until interrupted.
type ServeCmd struct {
	Listen string `default:"127.0.0.1:8080" placeholder:"HOST:PORT" help:"Address to listen on. Port 0 picks a free port."`
}

// releasesAddress is where a diskbench with the viewer page comes from.
const releasesAddress = "https://github.com/pkgshed/diskbench/releases"

// Run serves the page and prints its address. A diskbench that was built
// without the page says where to get one with it.
func (c *ServeCmd) Run(ctx context.Context, env *environment) error {
	handler, err := viewer.Handler(env.version)
	switch {
	case errors.Is(err, viewer.ErrNotIncluded):
		return fmt.Errorf("%w; the releases at %s and the container image include it", err, releasesAddress)
	case err != nil:
		return err
	}

	var config net.ListenConfig
	listener, err := config.Listen(ctx, "tcp", c.Listen)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", c.Listen, err)
	}
	if _, err := fmt.Fprintf(env.stdout, "Viewer     http://%s/\n", listener.Addr()); err != nil {
		_ = listener.Close()
		return err
	}
	env.logger.Info("serving the viewer; press Ctrl-C to stop")
	return serve(ctx, listener, handler)
}

// shutdownGrace is how long open requests may take to finish after an
// interrupt.
const shutdownGrace = 5 * time.Second

// serve answers requests on listener until ctx ends, then lets open
// requests finish.
func serve(ctx context.Context, listener net.Listener, handler http.Handler) error {
	server := &http.Server{Handler: handler, ReadHeaderTimeout: 10 * time.Second}
	served := make(chan error, 1)
	go func() { served <- server.Serve(listener) }()

	select {
	case err := <-served:
		return fmt.Errorf("serve viewer: %w", err)
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownGrace)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("stop viewer server: %w", err)
	}
	if err := <-served; !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve viewer: %w", err)
	}
	return nil
}
