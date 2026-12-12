// Package jobfile reads diskbench job files: plain fio job files with a
// header of "# diskbench:<key> = <value>" comments that describe the test.
//
// A header looks like this:
//
//	# diskbench:title       = 4 KiB random read, QD32
//	# diskbench:category    = random
//	# diskbench:metric      = read.iops
//	# diskbench:sweep       = iodepth        (optional)
//	# diskbench:requires    = filesystem     (optional)
//	# diskbench:reference   = random/other   (optional)
//	# diskbench:description = What the test tells you.
//
// fio ignores the header because it is a comment, so every job file still
// runs with plain fio once its ${VARIABLES} are set in the environment.
package jobfile

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Sweep names the fio option that varies between the sections of a
// scaling test. The report plots results against its values.
type Sweep string

const (
	NoSweep        Sweep = ""
	SweepIODepth   Sweep = "iodepth"
	SweepNumJobs   Sweep = "numjobs"
	SweepBlockSize Sweep = "bs"
)

// Requirement restricts a job to one kind of target.
type Requirement string

const (
	AnyTarget           Requirement = ""
	RequiresFilesystem  Requirement = "filesystem"
	RequiresBlockDevice Requirement = "block-device"
)

// Job is a parsed job file.
type Job struct {
	// ID is the path below the jobs directory without the .fio
	// extension, for example "random/randread-4k-qd32".
	ID          string
	Title       string
	Category    string
	Description string
	Metric      Metric
	Sweep       Sweep
	Requires    Requirement
	// Reference is the ID of the job that this one varies, such as the
	// same I/O without an added load, or a shorter run of it. The report
	// compares the two. It is empty for a job without one.
	Reference string
	// Source is the unmodified file content handed to fio.
	Source   []byte
	Sections []Section
}

const headerPrefix = "diskbench:"

var headerKeys = []string{"title", "category", "metric", "sweep", "requires", "reference", "description"}

var variableReference = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)\}`)

// Parse reads a job file. The id becomes the job's ID.
func Parse(id string, source []byte) (Job, error) {
	header, err := parseHeader(source)
	if err != nil {
		return Job{}, fmt.Errorf("job %s: %w", id, err)
	}

	sections, err := parseSections(source)
	if err != nil {
		return Job{}, fmt.Errorf("job %s: %w", id, err)
	}

	job := Job{
		ID:          id,
		Title:       header["title"],
		Category:    header["category"],
		Description: header["description"],
		Reference:   header["reference"],
		Source:      source,
		Sections:    sections,
	}
	if err := job.applyHeader(header); err != nil {
		return Job{}, fmt.Errorf("job %s: %w", id, err)
	}
	if !slices.ContainsFunc(sections, func(s Section) bool { return !s.IsGlobal() }) {
		return Job{}, fmt.Errorf("job %s: no job section besides [global]", id)
	}
	return job, nil
}

func (j *Job) applyHeader(header map[string]string) error {
	for _, required := range []string{"title", "category", "metric"} {
		if header[required] == "" {
			return fmt.Errorf("missing header %s%s", headerPrefix, required)
		}
	}

	metric, err := ParseMetric(header["metric"])
	if err != nil {
		return err
	}
	j.Metric = metric

	switch sweep := Sweep(header["sweep"]); sweep {
	case NoSweep, SweepIODepth, SweepNumJobs, SweepBlockSize:
		j.Sweep = sweep
	default:
		return fmt.Errorf("unknown sweep %q, want iodepth, numjobs or bs", sweep)
	}

	switch requirement := Requirement(header["requires"]); requirement {
	case AnyTarget, RequiresFilesystem, RequiresBlockDevice:
		j.Requires = requirement
	default:
		return fmt.Errorf("unknown requirement %q, want filesystem or block-device", requirement)
	}
	return nil
}

// parseHeader collects the "# diskbench:<key> = <value>" lines. Unknown
// and repeated keys are errors, so a typo cannot silently drop metadata.
func parseHeader(source []byte) (map[string]string, error) {
	header := map[string]string{}
	for line := range strings.Lines(string(source)) {
		comment, isComment := strings.CutPrefix(strings.TrimSpace(line), "#")
		if !isComment {
			continue
		}

		entry, isHeader := strings.CutPrefix(strings.TrimSpace(comment), headerPrefix)
		if !isHeader {
			continue
		}

		key, value, found := strings.Cut(entry, "=")
		key, value = strings.TrimSpace(key), strings.TrimSpace(value)
		if !found {
			return nil, fmt.Errorf("header %s%s: want key = value", headerPrefix, key)
		}
		if !slices.Contains(headerKeys, key) {
			return nil, fmt.Errorf("unknown header %s%s, want one of %s", headerPrefix, key, strings.Join(headerKeys, ", "))
		}
		if _, repeated := header[key]; repeated {
			return nil, fmt.Errorf("header %s%s appears twice", headerPrefix, key)
		}
		header[key] = value
	}
	return header, nil
}

// Variables returns the names of the ${VARIABLES} the job file uses,
// sorted and without duplicates.
func (j Job) Variables() []string {
	var names []string
	for _, match := range variableReference.FindAllSubmatch(j.Source, -1) {
		names = append(names, string(match[1]))
	}
	slices.Sort(names)
	return slices.Compact(names)
}

// CheckVariables reports variables the job uses but env does not define.
// fio would silently replace them with an empty string.
func (j Job) CheckVariables(env map[string]string) error {
	var missing []string
	for _, name := range j.Variables() {
		if _, defined := env[name]; !defined {
			missing = append(missing, "${"+name+"}")
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("job %s uses undefined variables %s", j.ID, strings.Join(missing, ", "))
	}
	return nil
}

// expand replaces ${VARIABLES} in a value with their values from env.
func expand(value string, env map[string]string) string {
	return variableReference.ReplaceAllStringFunc(value, func(reference string) string {
		name := variableReference.FindStringSubmatch(reference)[1]
		return env[name]
	})
}
