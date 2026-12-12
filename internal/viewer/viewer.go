// Package viewer holds the viewer page, which shows the run archives that
// its reader opens in it, and serves it over HTTP.
//
// The page is a frontend build of the web/viewer project. Only a
// diskbench that is built with the "viewer" build tag includes it, so
// that a plain "go install" needs neither Node.js nor the built files.
package viewer

import (
	"errors"
	"net/http"
)

// ErrNotIncluded reports a diskbench that was built without the viewer
// page.
var ErrNotIncluded = errors.New("this diskbench was built without the viewer page")

// Included reports whether this diskbench includes the viewer page.
func Included() bool {
	_, err := files()
	return err == nil
}

// Handler returns the handler that serves the viewer page. It fails with
// ErrNotIncluded in a build without the page.
func Handler() (http.Handler, error) {
	built, err := files()
	if err != nil {
		return nil, err
	}
	return newHandler(built), nil
}
