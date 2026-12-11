package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/pkgshed/benchmarking-io/internal/profile"
	"github.com/pkgshed/benchmarking-io/internal/report"
	"github.com/pkgshed/benchmarking-io/internal/results"
	"github.com/pkgshed/benchmarking-io/internal/runner"
	"github.com/pkgshed/benchmarking-io/internal/target"
	"github.com/pkgshed/benchmarking-io/internal/units"
)

// supportedEngines are the asynchronous Linux engines that honour
// iodepth, which the queue depth tests depend on.
var supportedEngines = []string{"libaio", "io_uring"}

// runSettings are the flags shared by plan and run.
type runSettings struct {
	targetPath   string
	profileName  string
	suiteDir     string
	label        string
	resultsDir   string
	size         string
	rampTime     string
	settleTime   string
	runtimes     runtimeOverrides
	only         string
	ioEngine     string
	destroyData  string
	keepData     bool
	fioPath      string
	smartctlPath string
	skipHealth   bool
}

// runtimeOverrides collects repeated --runtime class=duration flags.
type runtimeOverrides map[profile.RuntimeClass]time.Duration

func (o runtimeOverrides) String() string {
	var parts []string
	for class, duration := range o {
		parts = append(parts, fmt.Sprintf("%s=%s", class, duration))
	}
	return strings.Join(parts, ",")
}

func (o runtimeOverrides) Set(text string) error {
	name, value, found := strings.Cut(text, "=")
	if !found {
		return fmt.Errorf("want class=duration, for example sustained=45m")
	}
	class, err := profile.ParseRuntimeClass(name)
	if err != nil {
		return err
	}
	duration, err := profile.ParseWholeSeconds(value)
	if err != nil || duration <= 0 {
		return fmt.Errorf("runtime %s: want a positive whole number of seconds such as 90s or 30m", name)
	}
	o[class] = duration
	return nil
}

func newRunFlags(name string) (*flag.FlagSet, *runSettings) {
	settings := &runSettings{runtimes: runtimeOverrides{}}
	flags := flag.NewFlagSet(name, flag.ContinueOnError)
	flags.StringVar(&settings.targetPath, "target", "", "directory on the filesystem under test, or a block device (required)")
	flags.StringVar(&settings.profileName, "profile", "standard", "profile to run: quick, standard, full, or one from --suite")
	flags.StringVar(&settings.suiteDir, "suite", "", "suite directory with jobs/ and profiles/ (default: built-in suite)")
	flags.StringVar(&settings.label, "label", "", "name of this run in reports (default: disk model or directory name)")
	flags.StringVar(&settings.resultsDir, "results", "results", "directory that receives the run directory; keep it off the disk under test")
	flags.StringVar(&settings.size, "size", "", "working set size, for example 32GiB (default: from the profile)")
	flags.StringVar(&settings.rampTime, "ramp-time", "", "ramp-up before measuring, for example 5s (default: from the profile)")
	flags.StringVar(&settings.settleTime, "settle-time", "", "idle pause between jobs, for example 30s (default: from the profile)")
	flags.Var(settings.runtimes, "runtime", "override a runtime class, for example sustained=45m; repeatable")
	flags.StringVar(&settings.only, "only", "", "comma-separated job IDs or categories to run from the profile")
	flags.StringVar(&settings.ioEngine, "ioengine", "libaio", "asynchronous engine for queue depth tests: libaio or io_uring")
	flags.StringVar(&settings.destroyData, "destroy-data", "", "confirm a raw block device target by repeating its path; its data is overwritten")
	flags.BoolVar(&settings.keepData, "keep-data", false, "keep the data file of a filesystem target after the run")
	flags.StringVar(&settings.fioPath, "fio", "fio", "fio executable")
	flags.StringVar(&settings.smartctlPath, "smartctl", "smartctl", "smartctl executable for drive health snapshots")
	flags.BoolVar(&settings.skipHealth, "no-health", false, "skip smartctl drive health snapshots")
	return flags, settings
}

// prepared is everything a run needs, resolved from the flags.
type prepared struct {
	plan     runner.Plan
	label    string
	fioPath  string
	smartctl string
}

func prepare(settings *runSettings) (prepared, error) {
	if settings.targetPath == "" {
		return prepared{}, errors.New("--target is required")
	}
	if !slices.Contains(supportedEngines, settings.ioEngine) {
		return prepared{}, fmt.Errorf("--ioengine %s: want one of %s", settings.ioEngine, strings.Join(supportedEngines, ", "))
	}

	fioPath, err := exec.LookPath(settings.fioPath)
	if err != nil {
		return prepared{}, fmt.Errorf("find fio: %w", err)
	}

	loaded, err := loadSuite(settings.suiteDir)
	if err != nil {
		return prepared{}, err
	}
	chosen, known := loaded.Profiles[settings.profileName]
	if !known {
		return prepared{}, fmt.Errorf("unknown profile %q, want one of %s", settings.profileName, strings.Join(loaded.SortedProfileNames(), ", "))
	}
	chosen, err = applyOverrides(chosen, settings)
	if err != nil {
		return prepared{}, err
	}

	inspected, err := target.Inspect(settings.targetPath)
	if err != nil {
		return prepared{}, err
	}
	if err := inspected.CheckUsable(chosen.Size, settings.destroyData); err != nil {
		return prepared{}, err
	}

	plan, err := runner.NewPlan(loaded, chosen, inspected, settings.ioEngine, splitList(settings.only))
	if err != nil {
		return prepared{}, err
	}

	return prepared{
		plan:     plan,
		label:    labelFor(settings.label, inspected),
		fioPath:  fioPath,
		smartctl: smartctlFor(settings),
	}, nil
}

func applyOverrides(chosen profile.Profile, settings *runSettings) (profile.Profile, error) {
	if settings.size != "" {
		size, err := units.ParseBytes(settings.size)
		if err != nil {
			return profile.Profile{}, fmt.Errorf("--size: %w", err)
		}
		chosen.Size = size
	}

	durations := []struct {
		flag  string
		text  string
		field *time.Duration
	}{
		{"--ramp-time", settings.rampTime, &chosen.RampTime},
		{"--settle-time", settings.settleTime, &chosen.SettleTime},
	}
	for _, duration := range durations {
		if duration.text == "" {
			continue
		}
		parsed, err := profile.ParseWholeSeconds(duration.text)
		if err != nil {
			return profile.Profile{}, fmt.Errorf("%s: %w", duration.flag, err)
		}
		*duration.field = parsed
	}

	runtimes := maps.Clone(chosen.Runtimes)
	maps.Copy(runtimes, settings.runtimes)
	chosen.Runtimes = runtimes
	return chosen, nil
}

// labelFor picks the run's name: the flag, else the model of the first
// disk, else the target's directory name.
func labelFor(label string, inspected target.Target) string {
	if label != "" {
		return label
	}
	if inspected.Device != nil && len(inspected.Device.Disks) > 0 && inspected.Device.Disks[0].Model != "" {
		return inspected.Device.Disks[0].Model
	}
	return filepath.Base(inspected.Path)
}

func smartctlFor(settings *runSettings) string {
	if settings.skipHealth {
		return ""
	}
	path, err := exec.LookPath(settings.smartctlPath)
	if err != nil {
		return ""
	}
	return path
}

func runPlan(arguments []string) error {
	flags, settings := newRunFlags("plan")
	if err := flags.Parse(arguments); err != nil {
		return err
	}

	ready, err := prepare(settings)
	if err != nil {
		return err
	}
	fmt.Printf("Label      %s\n", ready.label)
	fmt.Print(ready.plan.Describe())
	return nil
}

func runRun(arguments []string) error {
	flags, settings := newRunFlags("run")
	if err := flags.Parse(arguments); err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		// After the first interrupt, restore the default handling, so a
		// second Ctrl-C ends diskbench at once.
		<-ctx.Done()
		stop()
	}()

	ready, err := prepare(settings)
	if err != nil {
		return err
	}
	fmt.Printf("Label      %s\n", ready.label)
	fmt.Print(ready.plan.Describe())
	fmt.Println()

	runDir, err := runner.Execute(ctx, runner.Options{
		Plan:         ready.plan,
		Label:        ready.label,
		ResultsDir:   settings.resultsDir,
		FioPath:      ready.fioPath,
		SmartctlPath: ready.smartctl,
		KeepData:     settings.keepData,
		Tool:         toolVersion(),
		Progress:     os.Stdout,
		Interactive:  isTerminal(os.Stdout),
	})
	if err != nil {
		return err
	}

	reportDir := filepath.Join(runDir, "report")
	if err := writeReport([]string{runDir}, 0, reportDir); err != nil {
		return err
	}
	fmt.Printf("\nReport     %s\n", filepath.Join(reportDir, "index.html"))
	if ctx.Err() != nil {
		return errors.New("run interrupted; the report covers the jobs that finished")
	}
	return nil
}

func writeReport(runDirs []string, baseline int, outputDir string) error {
	var runs []results.Run
	for _, runDir := range runDirs {
		run, err := results.Load(runDir)
		if err != nil {
			return err
		}
		runs = append(runs, run)
	}
	model := report.NewModel(runs, baseline, toolVersion(), time.Now())
	return report.Write(outputDir, model)
}

func isTerminal(file *os.File) bool {
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func splitList(text string) []string {
	var items []string
	for item := range strings.SplitSeq(text, ",") {
		if trimmed := strings.TrimSpace(item); trimmed != "" {
			items = append(items, trimmed)
		}
	}
	return items
}
