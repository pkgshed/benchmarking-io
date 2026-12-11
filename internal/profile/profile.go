// Package profile reads benchmark profiles: JSON files that choose which
// jobs run, in which order, with which working-set size and runtimes.
package profile

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/pkgshed/benchmarking-io/internal/units"
)

// RuntimeClass names one of the runtimes a job file can refer to.
type RuntimeClass string

const (
	// Burst is a short run from a rested state, without ramp-up.
	Burst RuntimeClass = "burst"
	// Point is one point of a scaling sweep.
	Point RuntimeClass = "point"
	// Standard is the runtime of an ordinary steady test.
	Standard RuntimeClass = "standard"
	// Medium is a run of a few minutes.
	Medium RuntimeClass = "medium"
	// Sustained is a long run that exhausts caches and heats the drive.
	Sustained RuntimeClass = "sustained"
)

// RuntimeClasses lists every class in the order of increasing length.
var RuntimeClasses = []RuntimeClass{Burst, Point, Standard, Medium, Sustained}

// Variable returns the job file variable that carries the class's
// runtime in seconds.
func (c RuntimeClass) Variable() string {
	if c == Standard {
		return "RUNTIME"
	}
	return strings.ToUpper(string(c)) + "_RUNTIME"
}

// ParseRuntimeClass parses a class name.
func ParseRuntimeClass(text string) (RuntimeClass, error) {
	class := RuntimeClass(text)
	if !slices.Contains(RuntimeClasses, class) {
		return "", fmt.Errorf("unknown runtime class %q, want one of %s", text, classList())
	}
	return class, nil
}

func classList() string {
	names := make([]string, len(RuntimeClasses))
	for index, class := range RuntimeClasses {
		names[index] = string(class)
	}
	return strings.Join(names, ", ")
}

// Profile is a parsed profile.
type Profile struct {
	Name        string
	Description string
	// Size is the working set: the test file size, or the region of a
	// block device that the jobs use.
	Size units.Bytes
	// RampTime runs before measurement starts in jobs that use it.
	RampTime time.Duration
	// SettleTime is the idle pause after each job, so caches can drain.
	SettleTime time.Duration
	Runtimes   map[RuntimeClass]time.Duration
	// Jobs lists job IDs in the order they run.
	Jobs []string
}

// document is the JSON form of a profile.
type document struct {
	Description string            `json:"description"`
	Size        string            `json:"size"`
	RampTime    string            `json:"ramp_time"`
	SettleTime  string            `json:"settle_time"`
	Runtime     map[string]string `json:"runtime"`
	Jobs        []string          `json:"jobs"`
}

// Parse reads a profile. Unknown fields, missing runtime classes and
// repeated jobs are errors.
func Parse(name string, data []byte) (Profile, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()

	var doc document
	if err := decoder.Decode(&doc); err != nil {
		return Profile{}, fmt.Errorf("profile %s: decode: %w", name, err)
	}

	profile, err := doc.parse(name)
	if err != nil {
		return Profile{}, fmt.Errorf("profile %s: %w", name, err)
	}
	return profile, nil
}

func (doc document) parse(name string) (Profile, error) {
	size, err := units.ParseBytes(doc.Size)
	if err != nil {
		return Profile{}, fmt.Errorf("size: %w", err)
	}
	rampTime, err := ParseWholeSeconds(doc.RampTime)
	if err != nil {
		return Profile{}, fmt.Errorf("ramp_time: %w", err)
	}
	settleTime, err := ParseWholeSeconds(doc.SettleTime)
	if err != nil {
		return Profile{}, fmt.Errorf("settle_time: %w", err)
	}
	runtimes, err := parseRuntimes(doc.Runtime)
	if err != nil {
		return Profile{}, err
	}
	if len(doc.Jobs) == 0 {
		return Profile{}, fmt.Errorf("jobs: list is empty")
	}
	if repeated := firstRepeated(doc.Jobs); repeated != "" {
		return Profile{}, fmt.Errorf("jobs: %s appears twice", repeated)
	}

	return Profile{
		Name:        name,
		Description: doc.Description,
		Size:        size,
		RampTime:    rampTime,
		SettleTime:  settleTime,
		Runtimes:    runtimes,
		Jobs:        doc.Jobs,
	}, nil
}

func parseRuntimes(texts map[string]string) (map[RuntimeClass]time.Duration, error) {
	runtimes := map[RuntimeClass]time.Duration{}
	for _, name := range slices.Sorted(maps.Keys(texts)) {
		class, err := ParseRuntimeClass(name)
		if err != nil {
			return nil, fmt.Errorf("runtime: %w", err)
		}
		runtime, err := ParseWholeSeconds(texts[name])
		if err != nil {
			return nil, fmt.Errorf("runtime %s: %w", name, err)
		}
		if runtime <= 0 {
			return nil, fmt.Errorf("runtime %s: must be positive", name)
		}
		runtimes[class] = runtime
	}

	for _, class := range RuntimeClasses {
		if _, present := runtimes[class]; !present {
			return nil, fmt.Errorf("runtime: class %s is missing", class)
		}
	}
	return runtimes, nil
}

// ParseWholeSeconds parses a Go duration such as "90s" or "30m" and
// requires whole seconds, because fio takes runtimes in seconds.
func ParseWholeSeconds(text string) (time.Duration, error) {
	duration, err := time.ParseDuration(text)
	if err != nil {
		return 0, err
	}
	if duration < 0 || duration%time.Second != 0 {
		return 0, fmt.Errorf("%q is not a whole, non-negative number of seconds", text)
	}
	return duration, nil
}

func firstRepeated(values []string) string {
	seen := map[string]bool{}
	for _, value := range values {
		if seen[value] {
			return value
		}
		seen[value] = true
	}
	return ""
}

// Variables returns the job file variables the profile defines: the
// runtimes and the ramp time, all in whole seconds.
func (p Profile) Variables() map[string]string {
	variables := map[string]string{
		"RAMP_TIME": seconds(p.RampTime),
	}
	for class, runtime := range p.Runtimes {
		variables[class.Variable()] = seconds(runtime)
	}
	return variables
}

func seconds(duration time.Duration) string {
	return fmt.Sprintf("%d", int64(duration/time.Second))
}
