// Package viewer holds the viewer page, which shows the run archives that
// its reader opens in it, and serves it over HTTP.
package viewer

import _ "embed"

// page is the viewer frontend: one HTML file that the web/viewer
// project builds, with its script, styles and charts inlined. It holds
// no run.
//
//go:embed dist/index.html
var page string

// Page returns the viewer page.
func Page() string {
	return page
}
