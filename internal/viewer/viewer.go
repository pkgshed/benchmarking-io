// Package viewer holds the viewer page, which shows the run archives that
// its reader opens in it, and serves it over HTTP.
//
// The page is a frontend build of the web/viewer project. Only a
// diskbench that is built with the "viewer" build tag includes it, so
// that a plain "go install" needs neither Node.js nor the built files.
package viewer

import (
	"errors"
	"fmt"
	"io/fs"
	"net/http"
)

// licencesFile is the file of the build that holds the licence texts of
// the packages in the page. The build plugin of web/viewer writes it.
const licencesFile = "third-party-licences.txt"

// ErrNotIncluded reports a diskbench that was built without the viewer
// page.
var ErrNotIncluded = errors.New("this diskbench was built without the viewer page")

// Included reports whether this diskbench includes the viewer page.
func Included() bool {
	_, err := files()
	return err == nil
}

// Handler returns the handler that serves the viewer page. The page
// names version as the version of diskbench. Handler fails with
// ErrNotIncluded in a build without the page.
func Handler(version string) (http.Handler, error) {
	built, err := files()
	if err != nil {
		return nil, err
	}
	return newHandler(built, version)
}

// Licences returns the licence texts of the packages that the viewer
// page is built from. It fails with ErrNotIncluded in a build without
// the page.
func Licences() (string, error) {
	built, err := files()
	if err != nil {
		return "", err
	}
	text, err := fs.ReadFile(built, licencesFile)
	if err != nil {
		return "", fmt.Errorf("read licences of the viewer page: %w", err)
	}
	return string(text), nil
}
