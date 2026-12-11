// Package runner executes a benchmark profile against a target: it plans
// which jobs run, runs fio for each with the device monitor alongside,
// and records everything in a run directory.
package runner

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/pkgshed/benchmarking-io/internal/catalogue"
	"github.com/pkgshed/benchmarking-io/internal/jobfile"
	"github.com/pkgshed/benchmarking-io/internal/profile"
	"github.com/pkgshed/benchmarking-io/internal/target"
	"github.com/pkgshed/benchmarking-io/internal/units"
)

// PlannedJob is a job the profile selected, with the reason it will not
// run when it cannot.
type PlannedJob struct {
	Job        jobfile.Job
	Layout     jobfile.Layout
	SkipReason string
}

// Runs reports whether the job will run.
func (p PlannedJob) Runs() bool {
	return p.SkipReason == ""
}

// Plan is the ordered list of jobs with the variables fio receives.
type Plan struct {
	Profile   profile.Profile
	Target    target.Target
	IOEngine  string
	Variables map[string]string
	Jobs      []PlannedJob
}

// NewPlan selects the profile's jobs, filtered by only when it is not
// empty, and checks that each runnable job has every variable it uses.
// Each entry of only is a job ID or a category.
func NewPlan(suite catalogue.Suite, chosen profile.Profile, inspected target.Target, ioEngine string, only []string) (Plan, error) {
	if err := checkFilter(suite, chosen, only); err != nil {
		return Plan{}, err
	}

	variables := Variables(chosen, inspected, ioEngine)
	plan := Plan{Profile: chosen, Target: inspected, IOEngine: ioEngine, Variables: variables}

	for _, id := range chosen.Jobs {
		job := suite.Jobs[id]
		if !matchesFilter(job, only) {
			continue
		}

		planned := PlannedJob{Job: job, SkipReason: skipReason(job, inspected.Kind)}
		if planned.Runs() {
			if err := job.CheckVariables(variables); err != nil {
				return Plan{}, err
			}
			layout, err := job.Layout(variables)
			if err != nil {
				return Plan{}, err
			}
			planned.Layout = layout
		}
		plan.Jobs = append(plan.Jobs, planned)
	}

	if !slices.ContainsFunc(plan.Jobs, PlannedJob.Runs) {
		return Plan{}, fmt.Errorf("plan: no job of profile %s can run on a %s target", chosen.Name, inspected.Kind)
	}
	return plan, nil
}

// The log region of the working set: an eighth of it, at most
// maxLogSize, in whole blocks of logBlockSize.
const (
	maxLogSize   = units.Bytes(256 << 20)
	logBlockSize = units.Bytes(4 << 10)
)

// logSize returns the size of the log region at the start of the
// working set. Jobs that pair log writes with a background load write
// the log there and the load in the rest, so the two never share
// blocks. For working sets of whole MiB multiples of eight, the region
// is a whole number of MiB, which keeps the load aligned.
func logSize(workingSet units.Bytes) units.Bytes {
	size := min(workingSet/8, maxLogSize)
	return size - size%logBlockSize
}

// Variables returns the ${VARIABLES} that job files may use.
func Variables(chosen profile.Profile, inspected target.Target, ioEngine string) map[string]string {
	variables := chosen.Variables()
	variables["TARGET"] = inspected.DataPath
	variables["SIZE"] = strconv.FormatInt(int64(chosen.Size), 10)
	logRegion := logSize(chosen.Size)
	variables["LOG_SIZE"] = strconv.FormatInt(int64(logRegion), 10)
	variables["DATA_SIZE"] = strconv.FormatInt(int64(chosen.Size-logRegion), 10)
	variables["IOENGINE"] = ioEngine
	if inspected.Kind == target.Filesystem {
		variables["META_DIR"] = inspected.MetaDir
	}
	return variables
}

func skipReason(job jobfile.Job, kind target.Kind) string {
	switch {
	case job.Requires == jobfile.RequiresFilesystem && kind != target.Filesystem:
		return "needs a filesystem target"
	case job.Requires == jobfile.RequiresBlockDevice && kind != target.BlockDevice:
		return "needs a block device target"
	}
	return ""
}

// checkFilter refuses filter entries that match no job of the profile,
// so a typo does not silently run nothing.
func checkFilter(suite catalogue.Suite, chosen profile.Profile, only []string) error {
	for _, entry := range only {
		matches := slices.ContainsFunc(chosen.Jobs, func(id string) bool {
			return matchesFilter(suite.Jobs[id], []string{entry})
		})
		if !matches {
			return fmt.Errorf("plan: --only %s matches no job or category of profile %s", entry, chosen.Name)
		}
	}
	return nil
}

func matchesFilter(job jobfile.Job, only []string) bool {
	if len(only) == 0 {
		return true
	}
	return slices.ContainsFunc(only, func(entry string) bool {
		return entry == job.ID || entry == job.Category
	})
}

// Estimate returns the expected duration of the run, counting settle
// pauses, and how many jobs end only once they have moved their size.
func (p Plan) Estimate() (time.Duration, int) {
	var total time.Duration
	var unbounded, running int
	for _, planned := range p.Jobs {
		if !planned.Runs() {
			continue
		}
		bounded, sizeBound := planned.Layout.Estimate()
		total += bounded
		unbounded += sizeBound
		running++
	}
	if running > 1 {
		total += time.Duration(running-1) * p.Profile.SettleTime
	}
	return total, unbounded
}

// Describe renders the plan as text for the terminal.
func (p Plan) Describe() string {
	var builder strings.Builder
	fmt.Fprintf(&builder, "Profile    %s: %s\n", p.Profile.Name, p.Profile.Description)
	fmt.Fprintf(&builder, "Target     %s (%s)\n", p.Target.Path, p.Target.Kind)
	fmt.Fprintf(&builder, "Data       %s, working set %s\n", p.Target.DataPath, p.Profile.Size)
	fmt.Fprintf(&builder, "Engine     %s\n", p.IOEngine)

	var runtimes []string
	for _, class := range profile.RuntimeClasses {
		runtimes = append(runtimes, fmt.Sprintf("%s %s", class, units.FormatDuration(p.Profile.Runtimes[class])))
	}
	fmt.Fprintf(&builder, "Runtimes   %s; ramp %s, settle %s\n\n",
		strings.Join(runtimes, ", "), units.FormatDuration(p.Profile.RampTime), units.FormatDuration(p.Profile.SettleTime))

	for index, planned := range p.Jobs {
		fmt.Fprintf(&builder, "%3d  %-40s  %s\n", index+1, planned.Job.ID, planned.describeDuration())
	}

	total, unbounded := p.Estimate()
	fmt.Fprintf(&builder, "\nEstimated duration %s", formatEstimate(total))
	if unbounded > 0 {
		fmt.Fprintf(&builder, " plus %d size-bound stage(s) that depend on device speed", unbounded)
	}
	builder.WriteString("\n")
	return builder.String()
}

func (p PlannedJob) describeDuration() string {
	if !p.Runs() {
		return "skipped: " + p.SkipReason
	}
	bounded, unbounded := p.Layout.Estimate()
	switch {
	case unbounded > 0 && bounded == 0:
		return "size-bound"
	case unbounded > 0:
		return formatEstimate(bounded) + " + size-bound"
	}
	return formatEstimate(bounded)
}

func formatEstimate(duration time.Duration) string {
	return units.FormatDuration(duration)
}
