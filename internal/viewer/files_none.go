//go:build !viewer

package viewer

import "io/fs"

// files reports that this build leaves the viewer page out.
func files() (fs.FS, error) {
	return nil, ErrNotIncluded
}
