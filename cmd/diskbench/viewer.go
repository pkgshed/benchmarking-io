package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"

	"github.com/pkgshed/benchmarking-io/internal/report"
)

// ViewerCmd writes the viewer page to a file.
type ViewerCmd struct {
	Output string `arg:"" name:"file" type:"path" help:"HTML file to write, never replaced."`
}

// Run writes the page and prints its path.
func (c *ViewerCmd) Run(env *environment) error {
	page, err := report.ViewerPage()
	if err != nil {
		return err
	}
	if err := writeNewFile(c.Output, []byte(page)); err != nil {
		return err
	}
	_, err = fmt.Fprintln(env.stdout, c.Output)
	return err
}

// ServeCmd serves the viewer page over HTTP until interrupted.
type ServeCmd struct {
	Listen string `default:"127.0.0.1:8080" placeholder:"HOST:PORT" help:"Address to listen on. Port 0 picks a free port."`
}

// Run serves the page and prints its address.
func (c *ServeCmd) Run(ctx context.Context, env *environment) error {
	page, err := report.ViewerPage()
	if err != nil {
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
	return serve(ctx, listener, viewerHandler(page))
}

// viewerSecurityPolicy lets the page run its inlined code and styles, and
// nothing else. connect-src 'none' keeps every archive the page opens in
// the browser.
const viewerSecurityPolicy = "default-src 'none'; script-src 'unsafe-inline'; " +
	"style-src 'unsafe-inline'; img-src data: blob:; connect-src 'none'; " +
	"base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

// viewerHandler answers GET and HEAD requests for the root with the page,
// other paths with 404 Not Found and other methods with 405.
func viewerHandler(page string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(writer http.ResponseWriter, _ *http.Request) {
		header := writer.Header()
		header.Set("Content-Type", "text/html; charset=utf-8")
		header.Set("Content-Security-Policy", viewerSecurityPolicy)
		header.Set("X-Content-Type-Options", "nosniff")
		header.Set("Referrer-Policy", "no-referrer")
		// A failed write means the client went away. There is no one left
		// to tell.
		_, _ = io.WriteString(writer, page)
	})
	return mux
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
