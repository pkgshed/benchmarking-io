package main

import (
	"errors"
	"fmt"
	"io"

	"github.com/pkgshed/diskbench/internal/licences"
	"github.com/pkgshed/diskbench/internal/viewer"
)

// LicencesCmd prints the licence texts of the third-party software that
// this diskbench includes.
type LicencesCmd struct{}

// Run prints the licences of the Go modules, and of the packages of the
// viewer page when this diskbench includes the page.
func (c *LicencesCmd) Run(env *environment) error {
	goModules, err := licences.GoModules()
	if err != nil {
		return err
	}

	viewerPackages, err := viewer.Licences()
	switch {
	case errors.Is(err, viewer.ErrNotIncluded):
		viewerPackages = "This diskbench was built without the viewer page, so it includes none of its packages.\n"
	case err != nil:
		return err
	}

	_, err = io.WriteString(env.stdout, describeLicences(licences.Text(goModules), viewerPackages))
	return err
}

// describeLicences lays out the licence texts in two sections.
func describeLicences(goModules, viewerPackages string) string {
	return fmt.Sprintf(
		"diskbench includes the following third-party software.\n\n%s\n%s\n%s\n%s",
		heading("Go modules"), goModules,
		heading("Packages of the viewer page"), viewerPackages,
	)
}

// heading underlines a section title.
func heading(title string) string {
	underline := make([]byte, len(title))
	for index := range underline {
		underline[index] = '='
	}
	return title + "\n" + string(underline) + "\n"
}
