// Command diskbench runs a fio-based storage benchmark suite and turns
// the results into an offline HTML report with CSV and JSON exports.
//
// Usage:
//
//	diskbench list                          show profiles and jobs
//	diskbench plan --target DIR|DEVICE ...  show what a run would do
//	diskbench run  --target DIR|DEVICE ...  run a profile
//	diskbench report RUN_DIR...             build a report from runs
//	diskbench export-suite DIR              copy the built-in suite
//	diskbench version                       print the version
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"runtime/debug"
)

type command struct {
	name    string
	summary string
	run     func(arguments []string) error
}

func commands() []command {
	return []command{
		{"list", "Show the profiles and jobs of the suite", runList},
		{"plan", "Show what a run would do, without running fio", runPlan},
		{"run", "Run a profile against a directory or a block device", runRun},
		{"report", "Build an HTML report from one or more run directories", runReport},
		{"export-suite", "Copy the built-in job files and profiles to a directory", runExportSuite},
		{"version", "Print the version", runVersion},
	}
}

func usage() {
	fmt.Fprintf(os.Stderr, "diskbench evaluates storage with fio: throughput, IOPS, latency\n")
	fmt.Fprintf(os.Stderr, "percentiles, scaling, sustained behaviour and mixed workloads.\n\n")
	fmt.Fprintf(os.Stderr, "Usage: diskbench <command> [flags]\n\nCommands:\n")
	for _, entry := range commands() {
		fmt.Fprintf(os.Stderr, "  %-13s %s\n", entry.name, entry.summary)
	}
	fmt.Fprintf(os.Stderr, "\nRun diskbench <command> -h for the flags of a command.\n")
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	name := os.Args[1]
	for _, entry := range commands() {
		if entry.name != name {
			continue
		}
		err := entry.run(os.Args[2:])
		if errors.Is(err, flag.ErrHelp) {
			os.Exit(0)
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "diskbench %s: %v\n", name, err)
			os.Exit(1)
		}
		return
	}

	if name == "-h" || name == "--help" || name == "help" {
		usage()
		return
	}
	fmt.Fprintf(os.Stderr, "diskbench: unknown command %q\n\n", name)
	usage()
	os.Exit(2)
}

// toolVersion names the program and its version for manifests and
// reports. Module and pseudo-versions already carry the commit; a plain
// development build gets the commit appended.
func toolVersion() string {
	info, available := debug.ReadBuildInfo()
	if !available {
		return "diskbench"
	}

	version := "diskbench " + info.Main.Version
	if info.Main.Version != "(devel)" {
		return version
	}
	for _, setting := range info.Settings {
		if setting.Key == "vcs.revision" && len(setting.Value) >= 12 {
			version += " " + setting.Value[:12]
		}
	}
	return version
}

func runVersion(arguments []string) error {
	flags := flag.NewFlagSet("version", flag.ContinueOnError)
	if err := flags.Parse(arguments); err != nil {
		return err
	}
	fmt.Println(toolVersion())
	return nil
}
