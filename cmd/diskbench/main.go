// Command diskbench runs a fio-based storage benchmark suite, packs each
// run into an archive, and serves a viewer page that shows archives.
//
// Run diskbench --help for the commands and their flags.
package main

import (
	"context"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"
	"time"

	"github.com/alecthomas/kong"
	"github.com/lmittmann/tint"
)

// CLI is the command-line interface. kong derives the commands, flags
// and help text from it.
type CLI struct {
	LogLevel slog.Level       `default:"info" placeholder:"LEVEL" help:"Log level: debug, info, warn or error."`
	Version  kong.VersionFlag `help:"Print the version and exit."`

	List        ListCmd        `cmd:"" help:"Show the profiles and jobs of the suite."`
	Plan        PlanCmd        `cmd:"" help:"Show what a run would do, without running fio."`
	Run         RunCmd         `cmd:"" help:"Run a profile against a directory or a block device."`
	Archive     ArchiveCmd     `cmd:"" help:"Pack a run into one file that the viewer page opens."`
	Serve       ServeCmd       `cmd:"" help:"Serve the viewer page, which opens run archives, over HTTP."`
	ExportSuite ExportSuiteCmd `cmd:"" name:"export-suite" help:"Copy the built-in job files and profiles to a directory."`
	Licences    LicencesCmd    `cmd:"" aliases:"licenses" help:"Print the licences of the third-party software in diskbench."`
}

// environment is what every command's Run method receives: where to
// write its output and how to log.
type environment struct {
	stdout io.Writer
	logger *slog.Logger
	// terminal is set when standard error is a terminal, which may show
	// fio's live status line.
	terminal io.Writer
	tool     string
	// version is the version of this diskbench, as buildVersion finds
	// it.
	version string
}

const description = "diskbench evaluates storage with fio: throughput, IOPS, latency " +
	"percentiles, scaling, sustained behaviour and mixed workloads."

// parserOptions configure kong for main and the tests alike.
func parserOptions() []kong.Option {
	return []kong.Option{
		kong.Name("diskbench"),
		kong.Description(description),
		kong.UsageOnError(),
		kong.Vars{"version": toolVersion()},
	}
}

func main() {
	var cli CLI
	command := kong.Parse(&cli, parserOptions()...)

	// The first Ctrl-C stops the current fio job cleanly. Once it has
	// arrived, the default handling returns, so a second one ends
	// diskbench at once.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		stop()
	}()

	command.BindTo(ctx, (*context.Context)(nil))
	command.FatalIfErrorf(command.Run(newEnvironment(cli.LogLevel)))
}

func newEnvironment(level slog.Level) *environment {
	terminal := isTerminal(os.Stderr)
	env := &environment{
		stdout:  os.Stdout,
		logger:  newLogger(os.Stderr, level, terminal),
		tool:    toolVersion(),
		version: buildVersion(),
	}
	if terminal {
		env.terminal = os.Stderr
	}
	return env
}

// newLogger logs to output with tint, in colour when output is a
// terminal and NO_COLOR is unset (https://no-color.org).
func newLogger(output io.Writer, level slog.Level, terminal bool) *slog.Logger {
	return slog.New(tint.NewTextHandler(output, &tint.Options{
		Level:      level,
		TimeFormat: time.TimeOnly,
		NoColor:    !terminal || os.Getenv("NO_COLOR") != "",
	}))
}

func isTerminal(file *os.File) bool {
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

// buildVersion is the version of this diskbench: a release version, a
// pseudo-version, or "(devel)" with the commit of a development build.
// Module and pseudo-versions already carry the commit. buildVersion is
// empty when the binary carries no build information.
func buildVersion() string {
	info, available := debug.ReadBuildInfo()
	if !available {
		return ""
	}

	version := info.Main.Version
	if version != "(devel)" {
		return version
	}
	for _, setting := range info.Settings {
		if setting.Key == "vcs.revision" && len(setting.Value) >= 12 {
			return version + " " + setting.Value[:12]
		}
	}
	return version
}

// toolVersion names the program and its version for manifests and
// reports.
func toolVersion() string {
	version := buildVersion()
	if version == "" {
		return "diskbench"
	}
	return "diskbench " + version
}
