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

// fixtureVersion is the version of diskbench that the fixture handler
// writes into the page.
const fixtureVersion = "v1.2.3"

// pageFixture is a built page with the given head.
func pageFixture(head string) []byte {
	return []byte("<html><head>" + head + "</head></html>")
}

// buildFixture is a small viewer build: the page, a content-named script
// and a file with a fixed name.
func buildFixture() fstest.MapFS {
	return fstest.MapFS{
		"index.html":               {Data: pageFixture(versionElement(placeholderVersion) + title)},
		"assets/index-abc123.js":   {Data: []byte("console.log('viewer')")},
		"assets/index-abc123.css":  {Data: []byte("body{}")},
		"third-party-licences.txt": {Data: []byte("licences")},
	}
}

func get(t *testing.T, method, target string) *httptest.ResponseRecorder {
	t.Helper()
	recorder := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(t.Context(), method, target, nil)
	handler, err := newHandler(buildFixture(), fixtureVersion)
	require.NoError(t, err)
	handler.ServeHTTP(recorder, request)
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
			assert.Contains(t, response.Body.String(), `content="v1.2.3"`)
			assert.Equal(t, "text/html; charset=utf-8", response.Header().Get("Content-Type"))
			assert.Equal(t, "no-cache", response.Header().Get("Cache-Control"))
		})
	}
}

func TestHandlerWritesTheVersionIntoThePage(t *testing.T) {
	tests := map[string]struct {
		version string
		want    string
	}{
		"release": {
			version: "v0.2.0",
			want:    `<meta name="diskbench-version" content="v0.2.0" />`,
		},
		"development build": {
			version: "(devel) 0123456789ab",
			want:    `<meta name="diskbench-version" content="(devel) 0123456789ab" />`,
		},
		"no build information": {
			version: "",
			want:    `<meta name="diskbench-version" content="" />`,
		},
		"markup stays text": {
			version: `v1"><script>`,
			want:    `<meta name="diskbench-version" content="v1&#34;&gt;&lt;script&gt;" />`,
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			// Arrange
			handler, err := newHandler(buildFixture(), test.version)
			require.NoError(t, err)
			recorder := httptest.NewRecorder()

			// Act
			handler.ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil))

			// Assert
			require.Equal(t, http.StatusOK, recorder.Code)
			assert.Contains(t, recorder.Body.String(), test.want)
			assert.NotContains(t, recorder.Body.String(), `content="dev"`)
		})
	}
}

func TestHandlerNeedsOneVersionElementInThePage(t *testing.T) {
	tests := map[string][]byte{
		"none": pageFixture(title),
		"two":  pageFixture(versionElement(placeholderVersion) + versionElement(placeholderVersion)),
	}
	for name, page := range tests {
		t.Run(name, func(t *testing.T) {
			// Arrange
			files := buildFixture()
			files["index.html"] = &fstest.MapFile{Data: page}

			// Act
			_, err := newHandler(files, fixtureVersion)

			// Assert
			require.ErrorContains(t, err, "version element")
		})
	}
}

func TestHandlerNeedsThePage(t *testing.T) {
	// Arrange
	files := buildFixture()
	delete(files, "index.html")

	// Act
	_, err := newHandler(files, fixtureVersion)

	// Assert
	require.ErrorContains(t, err, "read viewer page")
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
