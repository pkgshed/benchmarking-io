//go:build viewer

package viewer

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// assetReference finds the scripts and styles that the built page loads.
var assetReference = regexp.MustCompile(`(?:src|href)="/(assets/[^"]+)"`)

func TestBuildWithTheViewer(t *testing.T) {
	// Act
	handler, err := Handler()

	// Assert
	require.NoError(t, err)
	assert.True(t, Included())

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil))
	require.Equal(t, http.StatusOK, recorder.Code)
	page := recorder.Body.String()
	assert.Contains(t, page, title)
	assert.NotContains(t, page, "Fixture disk", "the page holds no run")
}

// The strict policy only works for a page without inline code, and the
// page only works when the build holds every file it loads.
func TestBuiltPageLoadsOnlyFilesOfTheBuild(t *testing.T) {
	// Arrange
	built, err := files()
	require.NoError(t, err)
	page, err := fs.ReadFile(built, indexPage)
	require.NoError(t, err)

	// Act
	references := assetReference.FindAllStringSubmatch(string(page), -1)

	// Assert
	require.NotEmpty(t, references, "the page loads its script from the assets directory")
	for _, reference := range references {
		_, err := fs.Stat(built, reference[1])
		require.NoError(t, err, reference[1])
	}
	assert.NotRegexp(t, `<script(?: type="module")?>`, string(page), "an inline script would be blocked")
	assert.NotContains(t, string(page), "<style", "an inline style would be blocked")
}
