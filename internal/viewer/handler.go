package viewer

import (
	"io"
	"net/http"
)

// securityPolicy lets the page run its inlined code and styles, and
// nothing else. connect-src 'none' keeps every archive the page opens in
// the browser.
const securityPolicy = "default-src 'none'; script-src 'unsafe-inline'; " +
	"style-src 'unsafe-inline'; img-src data: blob:; connect-src 'none'; " +
	"base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

// Handler answers GET and HEAD requests for the root with the viewer
// page, other paths with 404 Not Found and other methods with 405.
func Handler() http.Handler {
	return newHandler(page)
}

func newHandler(content string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(writer http.ResponseWriter, _ *http.Request) {
		header := writer.Header()
		header.Set("Content-Type", "text/html; charset=utf-8")
		header.Set("Content-Security-Policy", securityPolicy)
		header.Set("X-Content-Type-Options", "nosniff")
		header.Set("Referrer-Policy", "no-referrer")
		// A failed write means the client went away. There is no one left
		// to tell.
		_, _ = io.WriteString(writer, content)
	})
	return mux
}
