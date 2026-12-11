// Package suite holds the built-in benchmark suite: the fio job files and
// the profiles that select and time them.
//
// The files live next to this source file as plain text, so they can be
// read, edited and run with fio directly. They are embedded into the
// diskbench binary so it works without a checkout of this repository.
package suite

import "embed"

// Files holds the jobs and profiles directories of the built-in suite.
//
//go:embed jobs profiles
var Files embed.FS
