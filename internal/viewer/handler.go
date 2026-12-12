package viewer

import (
	"io/fs"
	"net/http"
	"path"
	"strings"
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

// handler serves the files of a viewer build. It serves nothing else:
// it has no endpoint that takes data.
type handler struct {
	files fs.FS
}

func newHandler(files fs.FS) http.Handler {
	return handler{files: files}
}

// ServeHTTP answers GET and HEAD requests for the page and its files,
// other paths with 404 Not Found and other methods with 405.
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
	http.ServeFileFS(writer, request, h.files, name)
}

// resolve maps a request path to a file of the build. The root is the
// page. A path that names the page file itself, a directory, or nothing
// is not found, so the page has one address.
func (h handler) resolve(requestPath string) (string, bool) {
	if requestPath == "/" {
		return indexPage, true
	}

	name := strings.TrimPrefix(path.Clean(requestPath), "/")
	if name == indexPage || !fs.ValidPath(name) {
		return "", false
	}
	info, err := fs.Stat(h.files, name)
	if err != nil || info.IsDir() {
		return "", false
	}
	return name, true
}

// cachePolicy lets a browser keep content-named files, and has it ask
// again for the others, whose content changes with the build.
func cachePolicy(name string) string {
	if strings.HasPrefix(name, assetsDir) {
		return cacheForever
	}
	return cacheRevalidate
}
