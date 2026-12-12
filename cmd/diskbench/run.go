package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/pkgshed/diskbench/internal/archive"
	"github.com/pkgshed/diskbench/internal/labels"
	"github.com/pkgshed/diskbench/internal/profile"
	"github.com/pkgshed/diskbench/internal/report"
	"github.com/pkgshed/diskbench/internal/runner"
	"github.com/pkgshed/diskbench/internal/target"
	"github.com/pkgshed/diskbench/internal/units"
	"github.com/pkgshed/diskbench/internal/viewer"
)

// selection holds the flags that choose what a run does. plan and run
// share them.
type selection struct {
	Target      string                                 `required:"" type:"path" placeholder:"DIR|DEVICE" help:"Directory on the filesystem under test, or a block device."`
	Profile     string                                 `default:"standard" help:"Profile to run: quick, standard, full, or one from --suite."`
	Suite       string                                 `type:"existingdir" placeholder:"DIR" help:"Suite directory with jobs/ and profiles/; the built-in suite when unset."`
	Name        string                                 `placeholder:"TEXT" help:"Name of the run in the viewer; the disk model or directory name when unset."`
	Label       []string                               `sep:"none" placeholder:"KEY=VALUE" help:"Attach a free-text label to the run, for example raid=raid10. Repeatable."`
	Size        *units.Bytes                           `placeholder:"SIZE" help:"Working set size, for example 32GiB; from the profile when unset."`
	RampTime    *time.Duration                         `placeholder:"DURATION" help:"Ramp-up before measuring, for example 5s; from the profile when unset."`
	SettleTime  *time.Duration                         `placeholder:"DURATION" help:"Idle pause between jobs, for example 30s; from the profile when unset."`
	Runtime     map[profile.RuntimeClass]time.Duration `placeholder:"CLASS=DURATION" help:"Override a runtime class (burst, point, standard, medium, sustained), for example sustained=45m. Repeatable."`
	Only        []string                               `placeholder:"ID|CATEGORY" help:"Run only these job IDs or categories of the profile. Comma-separated or repeated."`
	IOEngine    string                                 `name:"ioengine" enum:"libaio,io_uring" default:"libaio" help:"Asynchronous engine for queue depth tests: libaio or io_uring."`
	DestroyData string                                 `type:"path" placeholder:"DEVICE" help:"Confirm a raw block device target by repeating its path. Its data is overwritten."`
	Fio         string                                 `default:"fio" help:"fio executable."`
}

// settingFlags names the flag of each setting of a run. A label may not
// use the key of a setting, because a run has one value for it: the one
// that its flag set.
var settingFlags = map[string]string{
	report.FactName:       "--name",
	report.FactProfile:    "--profile",
	report.FactSize:       "--size",
	report.FactIOEngine:   "--ioengine",
	report.FactTarget:     "--target",
	report.FactRuntime:    "--runtime",
	report.FactRampTime:   "--ramp-time",
	report.FactSettleTime: "--settle-time",
}

// parseLabels reads the --label flags.
func parseLabels(pairs []string) (map[string]string, error) {
	parsed, err := labels.Parse(pairs)
	switch {
	case errors.Is(err, labels.ErrNoSeparator):
		return nil, fmt.Errorf("--label: %w; to name the run, use --name", err)
	case err != nil:
		return nil, fmt.Errorf("--label: %w", err)
	}
	for key := range parsed {
		if flag, isSetting := settingFlags[key]; isSetting {
			return nil, fmt.Errorf("--label %s: %q is a setting of the run; set it with %s", key, key, flag)
		}
	}
	return parsed, nil
}

// Validate rejects labels that diskbench cannot record, and runtime
// values that fio cannot take. kong calls it after parsing.
func (s *selection) Validate() error {
	if _, err := parseLabels(s.Label); err != nil {
		return err
	}
	for class, runtime := range s.Runtime {
		if _, err := profile.ParseRuntimeClass(string(class)); err != nil {
			return fmt.Errorf("--runtime: %w", err)
		}
		if err := checkWholeSeconds(runtime, true); err != nil {
			return fmt.Errorf("--runtime %s: %w", class, err)
		}
	}
	for flag, duration := range map[string]*time.Duration{"--ramp-time": s.RampTime, "--settle-time": s.SettleTime} {
		if duration == nil {
			continue
		}
		if err := checkWholeSeconds(*duration, false); err != nil {
			return fmt.Errorf("%s: %w", flag, err)
		}
	}
	return nil
}

// checkWholeSeconds enforces what fio accepts: whole seconds.
func checkWholeSeconds(duration time.Duration, positive bool) error {
	switch {
	case duration%time.Second != 0:
		return fmt.Errorf("%s is not a whole number of seconds", duration)
	case positive && duration <= 0:
		return fmt.Errorf("%s is not positive", duration)
	case duration < 0:
		return fmt.Errorf("%s is negative", duration)
	}
	return nil
}

// prepared is everything a run needs, resolved from the flags.
type prepared struct {
	plan    runner.Plan
	name    string
	labels  map[string]string
	fioPath string
}

func (s *selection) prepare() (prepared, error) {
	fioPath, err := exec.LookPath(s.Fio)
	if err != nil {
		return prepared{}, fmt.Errorf("find fio: %w", err)
	}

	loaded, err := loadSuite(s.Suite)
	if err != nil {
		return prepared{}, err
	}
	chosen, known := loaded.Profiles[s.Profile]
	if !known {
		return prepared{}, fmt.Errorf("unknown profile %q, want one of %v", s.Profile, loaded.SortedProfileNames())
	}
	chosen = s.applyOverrides(chosen)

	inspected, err := target.Inspect(s.Target)
	if err != nil {
		return prepared{}, err
	}
	if err := inspected.CheckUsable(chosen.Size, s.DestroyData); err != nil {
		return prepared{}, err
	}

	plan, err := runner.NewPlan(loaded, chosen, inspected, s.IOEngine, s.Only)
	if err != nil {
		return prepared{}, err
	}
	// Validate has accepted the labels already.
	parsedLabels, err := parseLabels(s.Label)
	if err != nil {
		return prepared{}, err
	}
	return prepared{
		plan:    plan,
		name:    nameFor(s.Name, inspected),
		labels:  parsedLabels,
		fioPath: fioPath,
	}, nil
}

func (s *selection) applyOverrides(chosen profile.Profile) profile.Profile {
	if s.Size != nil {
		chosen.Size = *s.Size
	}
	if s.RampTime != nil {
		chosen.RampTime = *s.RampTime
	}
	if s.SettleTime != nil {
		chosen.SettleTime = *s.SettleTime
	}
	runtimes := maps.Clone(chosen.Runtimes)
	maps.Copy(runtimes, s.Runtime)
	chosen.Runtimes = runtimes
	return chosen
}

// nameFor picks the run's name: the flag, else the model of the first
// disk, else the target's directory name.
func nameFor(name string, inspected target.Target) string {
	if name != "" {
		return name
	}
	if inspected.Device != nil && len(inspected.Device.Disks) > 0 && inspected.Device.Disks[0].Model != "" {
		return inspected.Device.Disks[0].Model
	}
	return filepath.Base(inspected.Path)
}

// describePlan renders the name, the labels and the plan of a run for
// the terminal.
func describePlan(ready prepared) string {
	return fmt.Sprintf("Name       %s\nLabels     %s\n%s", ready.name, describeLabels(ready.labels), ready.plan.Describe())
}

// describeLabels lists labels as KEY=VALUE, sorted by key.
func describeLabels(parsed map[string]string) string {
	if len(parsed) == 0 {
		return "none"
	}
	pairs := make([]string, 0, len(parsed))
	for _, key := range slices.Sorted(maps.Keys(parsed)) {
		pairs = append(pairs, key+"="+parsed[key])
	}
	return strings.Join(pairs, ", ")
}

// PlanCmd shows what a run would do.
type PlanCmd struct {
	selection
}

// Run prints the plan.
func (c *PlanCmd) Run(env *environment) error {
	ready, err := c.prepare()
	if err != nil {
		return err
	}
	_, err = io.WriteString(env.stdout, describePlan(ready))
	return err
}

// RunCmd runs a profile.
type RunCmd struct {
	selection
	Results  string `default:"results" type:"path" placeholder:"DIR" help:"Directory that receives the run directory. Keep it off the disk under test."`
	KeepData bool   `help:"Keep the data file of a filesystem target after the run."`
	Smartctl string `default:"smartctl" help:"smartctl executable for drive health snapshots."`
	NoHealth bool   `help:"Skip smartctl drive health snapshots."`
}

// Run executes the plan, archives the run and prints the path of the
// archive.
func (c *RunCmd) Run(ctx context.Context, env *environment) error {
	ready, err := c.prepare()
	if err != nil {
		return err
	}
	if _, err := io.WriteString(env.stdout, describePlan(ready)+"\n"); err != nil {
		return err
	}

	runDir, err := runner.Execute(ctx, runner.Options{
		Plan:         ready.plan,
		Name:         ready.name,
		Labels:       ready.labels,
		ResultsDir:   c.Results,
		FioPath:      ready.fioPath,
		SmartctlPath: c.smartctlPath(),
		KeepData:     c.KeepData,
		Tool:         env.tool,
		Logger:       env.logger,
		Status:       env.terminal,
	})
	if err != nil {
		return err
	}

	archivePath := archive.PathFor(runDir)
	if err := archiveRun(runDir, archivePath, env.tool); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(env.stdout, "Archive    %s\nView       %s\n", archivePath, viewHint(viewer.Included())); err != nil {
		return err
	}
	if ctx.Err() != nil {
		return errors.New("run interrupted; the archive covers the jobs that finished")
	}
	return nil
}

// viewHint says how to look at a run. A diskbench without the viewer
// page cannot point to its own serve command.
func viewHint(hasViewer bool) string {
	if hasViewer {
		return `run "diskbench serve" and open the archive in its page`
	}
	return "open the archive in the viewer page of a diskbench release; this build has no viewer"
}

// smartctlPath returns the smartctl executable, or an empty string when
// health snapshots are disabled or smartctl is not installed.
func (c *RunCmd) smartctlPath() string {
	if c.NoHealth {
		return ""
	}
	path, err := exec.LookPath(c.Smartctl)
	if err != nil {
		return ""
	}
	return path
}
