package viewer

import (
	"bytes"
	"fmt"
	"html"
	"io/fs"
	"net/http"
	"path"
	"slices"
	"strings"
	"time"
)

// securityPolicy lets the page load scripts, styles, images and fonts
// from this server only, and run no inline code. connect-src 'none'
// forbids the page to send or fetch anything, so every archive that its
// reader opens stays in the browser.
const securityPolicy = "default-src 'none'; script-src 'self'; style-src 'self'; " +
	"img-src 'self' data: blob:; font-src 'self'; connect-src 'none'; " +
	"base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

const (
	indexPage = "index.html"
	// The build names the files below assetsDir after their content, so
	// a name never gets other content.
	assetsDir = "assets/"

	cacheForever    = "public, max-age=31536000, immutable"
	cacheRevalidate = "no-cache"
)

// placeholderVersion is the version that the source of the page names.
// The development server of the page keeps it.
const placeholderVersion = "dev"

// versionElement is the element of the page that names the version of
// the diskbench that serves it.
func versionElement(version string) string {
	return `<meta name="diskbench-version" content="` + html.EscapeString(version) + `" />`
}

// pageWithVersion reads the built page and writes version into its
// version element.
func pageWithVersion(files fs.FS, version string) ([]byte, error) {
	page, err := fs.ReadFile(files, indexPage)
	if err != nil {
		return nil, fmt.Errorf("read viewer page: %w", err)
	}

	placeholder := []byte(versionElement(placeholderVersion))
	if count := bytes.Count(page, placeholder); count != 1 {
		return nil, fmt.Errorf("find version element of viewer page: found %d, want 1", count)
	}
	return bytes.Replace(page, placeholder, []byte(versionElement(version)), 1), nil
}

// handler serves the files of a viewer build, and the page for the
// routes of the page. It serves nothing else: it has no endpoint that
// takes data.
type handler struct {
	files fs.FS
	// page is the built page with the version of diskbench in it.
	page []byte
}

func newHandler(files fs.FS, version string) (http.Handler, error) {
	page, err := pageWithVersion(files, version)
	if err != nil {
		return nil, err
	}
	return handler{files: files, page: page}, nil
}

// ServeHTTP answers GET and HEAD requests for the page, its routes and
// its files, missing files with 404 Not Found and other methods with
// 405.
func (h handler) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet && request.Method != http.MethodHead {
		writer.Header().Set("Allow", "GET, HEAD")
		http.Error(writer, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	name, found := h.resolve(request.URL.Path)
	if !found {
		http.NotFound(writer, request)
		return
	}

	header := writer.Header()
	header.Set("Content-Security-Policy", securityPolicy)
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("Referrer-Policy", "no-referrer")
	header.Set("Cache-Control", cachePolicy(name))
	if name == indexPage {
		// The page has no time of change, so the browser loads it again.
		http.ServeContent(writer, request, indexPage, time.Time{}, bytes.NewReader(h.page))
		return
	}
	http.ServeFileFS(writer, request, h.files, name)
}

// resolve maps a request path to a file of the build. A file of the
// build is served as it is. Any other path that could be a route of the
// page, such as /about, gets the page, whose router shows the route or
// says that it names none. A path that looks like a file is not found
// when the build lacks it, so a missing script never comes back as HTML.
func (h handler) resolve(requestPath string) (string, bool) {
	// No address of the page climbs out of a directory.
	if slices.Contains(strings.Split(requestPath, "/"), "..") {
		return "", false
	}

	name := strings.TrimPrefix(path.Clean(requestPath), "/")
	switch {
	case name == "":
		return indexPage, true
	case name == indexPage || !fs.ValidPath(name):
		// The page has no address besides its routes.
		return "", false
	}

	if info, err := fs.Stat(h.files, name); err == nil && !info.IsDir() {
		return name, true
	}
	if isPageRoute(name) {
		return indexPage, true
	}
	return "", false
}

// isPageRoute reports whether a path that names no file of the build
// could be a route of the page. Routes have no file extension, and they
// never lie in the directory of the assets.
func isPageRoute(name string) bool {
	isAsset := name+"/" == assetsDir || strings.HasPrefix(name, assetsDir)
	return !isAsset && path.Ext(name) == ""
}

// cachePolicy lets a browser keep content-named files, and has it ask
// again for the others, whose content changes with the build.
func cachePolicy(name string) string {
	if strings.HasPrefix(name, assetsDir) {
		return cacheForever
	}
	return cacheRevalidate
}
