package report

import _ "embed"

// viewerPage is the report frontend: one self-contained HTML file that
// the web/report project builds, with its script, styles and charts
// inlined. It holds no run. It shows the run archives that its reader
// opens in it.
//
//go:embed frontend/index.html
var viewerPage string

// ViewerPage returns the page that opens run archives, for serving.
func ViewerPage() string {
	return viewerPage
}
