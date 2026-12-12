package viewer

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const title = "<title>Disk benchmark viewer</title>"

// buildFixture is a small viewer build: the page, a content-named script
// and a file with a fixed name.
func buildFixture() fstest.MapFS {
	return fstest.MapFS{
		"index.html":               {Data: []byte("<html>" + title + "</html>")},
		"assets/index-abc123.js":   {Data: []byte("console.log('viewer')")},
		"assets/index-abc123.css":  {Data: []byte("body{}")},
		"third-party-licences.txt": {Data: []byte("licences")},
	}
}

func get(t *testing.T, method, target string) *httptest.ResponseRecorder {
	t.Helper()
	recorder := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(t.Context(), method, target, nil)
	newHandler(buildFixture()).ServeHTTP(recorder, request)
	return recorder
}

func TestHandlerServesThePage(t *testing.T) {
	// Act
	response := get(t, http.MethodGet, "/")

	// Assert
	require.Equal(t, http.StatusOK, response.Code)
	assert.Contains(t, response.Body.String(), title)
	assert.Equal(t, "text/html; charset=utf-8", response.Header().Get("Content-Type"))
	assert.Equal(t, "no-cache", response.Header().Get("Cache-Control"), "the page changes with the build")
}

func TestHandlerServesContentNamedAssetsForCaching(t *testing.T) {
	tests := map[string]string{
		"/assets/index-abc123.js":  "text/javascript; charset=utf-8",
		"/assets/index-abc123.css": "text/css; charset=utf-8",
	}
	for target, contentType := range tests {
		t.Run(target, func(t *testing.T) {
			// Act
			response := get(t, http.MethodGet, target)

			// Assert
			require.Equal(t, http.StatusOK, response.Code)
			assert.Equal(t, contentType, response.Header().Get("Content-Type"))
			assert.Equal(t, "public, max-age=31536000, immutable", response.Header().Get("Cache-Control"))
		})
	}
}

func TestHandlerRevalidatesFilesWithFixedNames(t *testing.T) {
	// Act
	response := get(t, http.MethodGet, "/third-party-licences.txt")

	// Assert
	require.Equal(t, http.StatusOK, response.Code)
	assert.Equal(t, "licences", response.Body.String())
	assert.Equal(t, "no-cache", response.Header().Get("Cache-Control"))
}

// The policy keeps opened archives in the browser, and it holds for
// every file, because a script file can be opened as a page too.
func TestHandlerSendsTheSecurityPolicyWithEveryFile(t *testing.T) {
	for _, target := range []string{"/", "/assets/index-abc123.js", "/third-party-licences.txt"} {
		t.Run(target, func(t *testing.T) {
			// Act
			header := get(t, http.MethodGet, target).Header()

			// Assert
			policy := header.Get("Content-Security-Policy")
			assert.Contains(t, policy, "connect-src 'none'")
			assert.Contains(t, policy, "script-src 'self'")
			assert.NotContains(t, policy, "unsafe-inline")
			assert.Equal(t, "nosniff", header.Get("X-Content-Type-Options"))
		})
	}
}

// The router of the page shows its routes, so a reload of a route, or a
// link to one, must get the page.
func TestHandlerServesThePageForItsRoutes(t *testing.T) {
	for _, target := range []string{"/about", "/about/", "/a/route/the/page/may/not/know"} {
		t.Run(target, func(t *testing.T) {
			// Act
			response := get(t, http.MethodGet, target)

			// Assert
			require.Equal(t, http.StatusOK, response.Code)
			assert.Contains(t, response.Body.String(), title)
			assert.Equal(t, "text/html; charset=utf-8", response.Header().Get("Content-Type"))
			assert.Equal(t, "no-cache", response.Header().Get("Cache-Control"))
		})
	}
}

func TestHandlerRefusesEverythingElse(t *testing.T) {
	tests := map[string]struct {
		method string
		target string
		want   int
	}{
		"head of the page":         {http.MethodHead, "/", http.StatusOK},
		"a missing file":           {http.MethodGet, "/run.diskbench.zip", http.StatusNotFound},
		"a missing asset":          {http.MethodGet, "/assets/index-missing.js", http.StatusNotFound},
		"a missing asset route":    {http.MethodGet, "/assets/route", http.StatusNotFound},
		"the page by its file":     {http.MethodGet, "/index.html", http.StatusNotFound},
		"a directory":              {http.MethodGet, "/assets/", http.StatusNotFound},
		"a directory without dash": {http.MethodGet, "/assets", http.StatusNotFound},
		"a path out of the build":  {http.MethodGet, "/assets/../../etc/passwd", http.StatusNotFound},
		"a post to the page":       {http.MethodPost, "/", http.StatusMethodNotAllowed},
		"a put of an asset":        {http.MethodPut, "/assets/index-abc123.js", http.StatusMethodNotAllowed},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			// Act
			response := get(t, test.method, test.target)

			// Assert
			assert.Equal(t, test.want, response.Code)
		})
	}
}

func TestHandlerNamesTheAllowedMethods(t *testing.T) {
	// Act
	response := get(t, http.MethodDelete, "/")

	// Assert
	assert.Equal(t, "GET, HEAD", response.Header().Get("Allow"))
}
