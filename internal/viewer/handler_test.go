package viewer

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const title = "<title>Disk benchmark viewer</title>"

func TestPage(t *testing.T) {
	// Act
	content := Page()

	// Assert
	assert.Contains(t, content, title, "rebuild the frontend with `just frontend-build`")
	assert.NotContains(t, content, "Fixture disk", "the page holds no run")
}

func TestHandlerServesThePage(t *testing.T) {
	// Arrange
	handler := newHandler("<html>" + title + "</html>")
	recorder := httptest.NewRecorder()

	// Act
	handler.ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil))

	// Assert
	require.Equal(t, http.StatusOK, recorder.Code)
	assert.Contains(t, recorder.Body.String(), title)
	assert.Equal(t, "text/html; charset=utf-8", recorder.Header().Get("Content-Type"))
	assert.Contains(t, recorder.Header().Get("Content-Security-Policy"), "connect-src 'none'")
}

func TestHandlerAnswersOnlyTheRoot(t *testing.T) {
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
	handler := newHandler("<html></html>")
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
