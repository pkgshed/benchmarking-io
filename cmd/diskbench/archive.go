package main

import (
	"fmt"

	"github.com/pkgshed/benchmarking-io/internal/archive"
	"github.com/pkgshed/benchmarking-io/internal/results"
)

// ArchiveCmd packs a run into one file for the report page.
type ArchiveCmd struct {
	RunDir string `arg:"" name:"run-dir" type:"existingdir" help:"Run directory to archive."`
	Output string `type:"path" placeholder:"FILE" help:"Archive to write, never replaced; RUN-DIR.diskbench.zip when unset."`
}

// Run writes the archive and prints its path.
func (c *ArchiveCmd) Run(env *environment) error {
	output := c.Output
	if output == "" {
		output = archive.PathFor(c.RunDir)
	}
	if err := archiveRun(c.RunDir, output, env.tool); err != nil {
		return err
	}
	_, err := fmt.Fprintln(env.stdout, output)
	return err
}

func archiveRun(runDir, output, tool string) error {
	run, err := results.Load(runDir)
	if err != nil {
		return err
	}
	return archive.Write(output, run, tool)
}
