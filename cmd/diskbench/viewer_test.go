package main

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const viewerTitle = "<title>Disk benchmark viewer</title>"

func TestViewerWritesThePage(t *testing.T) {
	// Arrange
	output := filepath.Join(t.TempDir(), "viewer.html")

	// Act
	printed, err := run(t, "viewer", output)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, output+"\n", printed)
	page, readErr := os.ReadFile(output)
	require.NoError(t, readErr)
	assert.Contains(t, string(page), viewerTitle)
}

func TestViewerNeverReplacesAFile(t *testing.T) {
	// Arrange
	output := filepath.Join(t.TempDir(), "viewer.html")
	require.NoError(t, os.WriteFile(output, []byte("keep me"), 0o644))

	// Act
	_, err := run(t, "viewer", output)

	// Assert
	require.ErrorIs(t, err, os.ErrExist)
	page, readErr := os.ReadFile(output)
	require.NoError(t, readErr)
	assert.Equal(t, "keep me", string(page))
}

func TestViewerHandlerServesThePage(t *testing.T) {
	// Arrange
	handler := viewerHandler("<html>" + viewerTitle + "</html>")
	recorder := httptest.NewRecorder()

	// Act
	handler.ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil))

	// Assert
	require.Equal(t, http.StatusOK, recorder.Code)
	assert.Contains(t, recorder.Body.String(), viewerTitle)
	assert.Equal(t, "text/html; charset=utf-8", recorder.Header().Get("Content-Type"))
	assert.Contains(t, recorder.Header().Get("Content-Security-Policy"), "connect-src 'none'")
}

func TestViewerHandlerAnswersOnlyTheRoot(t *testing.T) {
	tests := map[string]struct {
		method string
		path   string
		want   int
	}{
		"head of the page":  {http.MethodHead, "/", http.StatusOK},
		"another path":      {http.MethodGet, "/run.diskbench.zip", http.StatusNotFound},
		"a path below root": {http.MethodGet, "/index.html", http.StatusNotFound},
		"another method":    {http.MethodPost, "/", http.StatusMethodNotAllowed},
	}
	handler := viewerHandler("<html></html>")
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			// Arrange
			recorder := httptest.NewRecorder()

			// Act
			handler.ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), test.method, test.path, nil))

			// Assert
			assert.Equal(t, test.want, recorder.Code)
		})
	}
}

func TestServeStopsWithItsContext(t *testing.T) {
	// Arrange
	var config net.ListenConfig
	listener, err := config.Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	stopped := make(chan error, 1)
	go func() { stopped <- serve(ctx, listener, viewerHandler(viewerTitle)) }()

	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+listener.Addr().String()+"/", nil)
	require.NoError(t, err)
	response, err := http.DefaultClient.Do(request)
	require.NoError(t, err)
	body, err := io.ReadAll(response.Body)
	_ = response.Body.Close()
	require.NoError(t, err)

	// Act
	cancel()

	// Assert
	assert.Equal(t, viewerTitle, string(body))
	select {
	case err := <-stopped:
		require.NoError(t, err)
	case <-time.After(shutdownGrace + time.Second):
		t.Fatal("serve kept running after its context ended")
	}
}
