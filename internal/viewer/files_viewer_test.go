//go:build viewer

package viewer

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// assetReference finds the scripts and styles that the built page loads.
var assetReference = regexp.MustCompile(`(?:src|href)="/(assets/[^"]+)"`)

// scriptTag finds the opening tag of every script element.
var scriptTag = regexp.MustCompile(`<script[^>]*>`)

func TestBuildWithTheViewer(t *testing.T) {
	// Act
	handler, err := Handler("v1.2.3")

	// Assert
	require.NoError(t, err)
	assert.True(t, Included())

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil))
	require.Equal(t, http.StatusOK, recorder.Code)
	page := recorder.Body.String()
	assert.Contains(t, page, title)
	assert.Contains(t, page, versionElement("v1.2.3"), "the page names the version of diskbench")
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
	for _, script := range scriptTag.FindAllString(string(page), -1) {
		assert.Contains(t, script, "src=", "an inline script would be blocked")
	}
	assert.NotContains(t, string(page), "<style", "an inline style would be blocked")
}

func TestLicencesWithTheViewer(t *testing.T) {
	// Act
	text, err := Licences()

	// Assert
	require.NoError(t, err)
	assert.Contains(t, text, "echarts")
	assert.Contains(t, text, "solid-js")
}

// The page redistributes its packages, whose licences ask for their
// texts to travel with the code.
func TestBuildHoldsTheLicencesOfItsPackages(t *testing.T) {
	// Arrange
	built, err := files()
	require.NoError(t, err)

	// Act
	text, textErr := fs.ReadFile(built, "third-party-licences.txt")
	module, moduleErr := fs.ReadFile(built, "third-party-licences.js")

	// Assert
	require.NoError(t, textErr)
	require.NoError(t, moduleErr)
	for _, name := range []string{"echarts", "zrender", "solid-js", "Apache License", "MIT License"} {
		assert.Contains(t, string(text), name)
	}
	assert.True(t, strings.HasPrefix(string(module), "export default "), "the page loads the notices as a script module")
	for _, name := range []string{`"viewerPackages"`, `"echarts"`, `"goModules"`, `"github.com/alecthomas/kong"`} {
		assert.Contains(t, string(module), name, "the About page lists the packages and the Go modules")
	}
}
