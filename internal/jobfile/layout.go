package jobfile

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Group is one fio reporting group. With group_reporting, fio prints one
// result per group, and the clones of all its sections are summed.
type Group struct {
	// ID is fio's groupid: the position of the group, counted from 0.
	ID       int
	Sections []string
	// Clones is the number of fio jobs (threads or processes) in the
	// group: the sum of numjobs over its sections.
	Clones int
	// FirstLog is the number fio gives the per-job log files of the
	// group's first clone. fio numbers the clones of a file from 1.
	FirstLog int
	// Stage counts the stonewalls before the group. Groups that share a
	// stage run at the same time.
	Stage int
}

// Stage is a set of sections that run at the same time.
type Stage struct {
	// Duration is the longest ramp time plus runtime of the stage.
	Duration time.Duration
	// Bounded is false when a section has no runtime and ends only once
	// it has transferred its size.
	Bounded bool
}

// Layout describes how fio runs a job file: its reporting groups, the
// stages they run in, and how long each stage takes.
type Layout struct {
	Groups []Group
	Stages []Stage
}

// Estimate returns the summed duration of the bounded stages and the
// number of stages whose duration depends on device speed.
func (l Layout) Estimate() (bounded time.Duration, unbounded int) {
	for _, stage := range l.Stages {
		if stage.Bounded {
			bounded += stage.Duration
		} else {
			unbounded++
		}
	}
	return bounded, unbounded
}

// GroupOf returns the group that contains the section with the given
// name.
func (l Layout) GroupOf(section string) (Group, bool) {
	for _, group := range l.Groups {
		if slices.Contains(group.Sections, section) {
			return group, true
		}
	}
	return Group{}, false
}

// Layout works out the groups and stages of the job with the variables
// in env substituted.
func (j Job) Layout(env map[string]string) (Layout, error) {
	globals := j.globalOptions(env)
	var layout Layout
	nextLog := 1

	for _, section := range j.Sections {
		if section.IsGlobal() {
			continue
		}

		options := mergeOptions(globals, section.Options, env)
		facts, err := readSectionFacts(options)
		if err != nil {
			return Layout{}, fmt.Errorf("job %s section [%s]: %w", j.ID, section.Name, err)
		}

		isFirst := len(layout.Groups) == 0
		if isFirst || facts.stonewall {
			layout.Stages = append(layout.Stages, Stage{Bounded: true})
		}
		if isFirst || facts.stonewall || facts.newGroup {
			layout.Groups = append(layout.Groups, Group{
				ID:       len(layout.Groups),
				FirstLog: nextLog,
				Stage:    len(layout.Stages) - 1,
			})
		}

		group := &layout.Groups[len(layout.Groups)-1]
		group.Sections = append(group.Sections, section.Name)
		group.Clones += facts.clones
		nextLog += facts.clones

		stage := &layout.Stages[len(layout.Stages)-1]
		stage.Duration = max(stage.Duration, facts.duration)
		stage.Bounded = stage.Bounded && facts.bounded
	}
	return layout, nil
}

func (j Job) globalOptions(env map[string]string) map[string]Option {
	globals := map[string]Option{}
	for _, section := range j.Sections {
		if section.IsGlobal() {
			globals = mergeOptions(globals, section.Options, env)
		}
	}
	return globals
}

// mergeOptions overlays options on base and substitutes variables.
func mergeOptions(base map[string]Option, options []Option, env map[string]string) map[string]Option {
	merged := make(map[string]Option, len(base)+len(options))
	maps.Copy(merged, base)
	for _, option := range options {
		option.Value = expand(option.Value, env)
		merged[option.Key] = option
	}
	return merged
}

// sectionFacts are the options of a section that shape the layout.
type sectionFacts struct {
	stonewall bool
	newGroup  bool
	clones    int
	duration  time.Duration
	bounded   bool
}

func readSectionFacts(options map[string]Option) (sectionFacts, error) {
	facts := sectionFacts{
		stonewall: isSet(options, "stonewall") || isSet(options, "wait_for_previous"),
		newGroup:  isSet(options, "new_group"),
		clones:    1,
	}

	if option, present := options["numjobs"]; present {
		clones, err := strconv.Atoi(option.Value)
		if err != nil || clones < 1 {
			return sectionFacts{}, fmt.Errorf("numjobs %q is not a positive integer", option.Value)
		}
		facts.clones = clones
	}

	runtime, hasRuntime, err := durationOption(options, "runtime")
	if err != nil {
		return sectionFacts{}, err
	}
	rampTime, _, err := durationOption(options, "ramp_time")
	if err != nil {
		return sectionFacts{}, err
	}

	// Without a runtime the section ends once it has moved its size,
	// which depends on the device. With one, time_based or not, the
	// runtime caps the section.
	facts.bounded = hasRuntime && runtime > 0
	facts.duration = rampTime + runtime
	return facts, nil
}

func isSet(options map[string]Option, key string) bool {
	option, present := options[key]
	if !present {
		return false
	}
	if !option.HasValue {
		return true
	}
	return option.Value != "0" && !strings.EqualFold(option.Value, "false")
}

func durationOption(options map[string]Option, key string) (time.Duration, bool, error) {
	option, present := options[key]
	if !present {
		return 0, false, nil
	}
	duration, err := ParseFioDuration(option.Value)
	if err != nil {
		return 0, false, fmt.Errorf("%s: %w", key, err)
	}
	return duration, true, nil
}

var fioTimeUnits = map[string]time.Duration{
	"":   time.Second,
	"us": time.Microsecond,
	"ms": time.Millisecond,
	"s":  time.Second,
	"m":  time.Minute,
	"h":  time.Hour,
	"d":  24 * time.Hour,
}

// ParseFioDuration parses a fio time value such as "60", "90s" or "5m".
// A bare number is in seconds, as in fio.
func ParseFioDuration(text string) (time.Duration, error) {
	trimmed := strings.TrimSpace(strings.ToLower(text))
	numberEnd := strings.IndexFunc(trimmed, func(r rune) bool { return r < '0' || r > '9' })
	if numberEnd == -1 {
		numberEnd = len(trimmed)
	}

	value, err := strconv.ParseInt(trimmed[:numberEnd], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("parse duration %q: want a whole number with an optional unit", text)
	}
	unit, known := fioTimeUnits[trimmed[numberEnd:]]
	if !known {
		return 0, fmt.Errorf("parse duration %q: unknown unit %q", text, trimmed[numberEnd:])
	}
	return time.Duration(value) * unit, nil
}
