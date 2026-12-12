//go:build viewer

package viewer

import (
	"embed"
	"fmt"
	"io/fs"
)

// dist is the build of the web/viewer project, which "just
// frontend-build" writes. The build of this package fails without it.
//
//go:embed dist
var dist embed.FS

// files returns the built viewer page and its assets.
func files() (fs.FS, error) {
	built, err := fs.Sub(dist, "dist")
	if err != nil {
		return nil, fmt.Errorf("open viewer build: %w", err)
	}
	return built, nil
}
