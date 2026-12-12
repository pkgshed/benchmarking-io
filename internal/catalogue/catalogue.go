// Package catalogue loads a benchmark suite, its job files and profiles,
// from a directory tree, and knows the categories that group the jobs.
package catalogue

import (
	"fmt"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/pkgshed/diskbench/internal/jobfile"
	"github.com/pkgshed/diskbench/internal/profile"
)

// Suite is a loaded benchmark suite.
type Suite struct {
	Jobs     map[string]jobfile.Job
	Profiles map[string]profile.Profile
}

const (
	jobsDir     = "jobs"
	profilesDir = "profiles"
)

// Load reads every jobs/**/*.fio and profiles/*.json file of fsys and
// checks that each profile names existing jobs.
func Load(fsys fs.FS) (Suite, error) {
	jobs, err := loadJobs(fsys)
	if err != nil {
		return Suite{}, err
	}
	profiles, err := loadProfiles(fsys)
	if err != nil {
		return Suite{}, err
	}

	for _, name := range slices.Sorted(maps.Keys(profiles)) {
		for _, id := range profiles[name].Jobs {
			if _, known := jobs[id]; !known {
				return Suite{}, fmt.Errorf("profile %s: unknown job %s", name, id)
			}
		}
	}
	if err := checkReferences(jobs); err != nil {
		return Suite{}, err
	}
	return Suite{Jobs: jobs, Profiles: profiles}, nil
}

// checkReferences makes sure that each reference names another job that
// measures the same kind of metric, so the report can compare the two.
func checkReferences(jobs map[string]jobfile.Job) error {
	for _, id := range slices.Sorted(maps.Keys(jobs)) {
		job := jobs[id]
		if job.Reference == "" {
			continue
		}
		reference, known := jobs[job.Reference]
		switch {
		case !known:
			return fmt.Errorf("job %s: reference to unknown job %s", id, job.Reference)
		case job.Reference == id:
			return fmt.Errorf("job %s: reference to itself", id)
		case reference.Metric.Kind != job.Metric.Kind:
			return fmt.Errorf("job %s: reference %s measures %s, not %s", id, job.Reference, reference.Metric.Kind, job.Metric.Kind)
		}
	}
	return nil
}

func loadJobs(fsys fs.FS) (map[string]jobfile.Job, error) {
	jobs := map[string]jobfile.Job{}
	err := fs.WalkDir(fsys, jobsDir, func(filePath string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || path.Ext(filePath) != ".fio" {
			return nil
		}

		source, err := fs.ReadFile(fsys, filePath)
		if err != nil {
			return err
		}
		id := strings.TrimSuffix(strings.TrimPrefix(filePath, jobsDir+"/"), ".fio")
		job, err := jobfile.Parse(id, source)
		if err != nil {
			return err
		}
		jobs[id] = job
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("load jobs: %w", err)
	}
	if len(jobs) == 0 {
		return nil, fmt.Errorf("load jobs: no .fio files below %s", jobsDir)
	}
	return jobs, nil
}

func loadProfiles(fsys fs.FS) (map[string]profile.Profile, error) {
	paths, err := fs.Glob(fsys, profilesDir+"/*.json")
	if err != nil {
		return nil, fmt.Errorf("load profiles: %w", err)
	}

	profiles := map[string]profile.Profile{}
	for _, filePath := range paths {
		data, err := fs.ReadFile(fsys, filePath)
		if err != nil {
			return nil, fmt.Errorf("load profiles: %w", err)
		}
		name := strings.TrimSuffix(path.Base(filePath), ".json")
		parsed, err := profile.Parse(name, data)
		if err != nil {
			return nil, fmt.Errorf("load profiles: %w", err)
		}
		profiles[name] = parsed
	}
	if len(profiles) == 0 {
		return nil, fmt.Errorf("load profiles: no .json files in %s", profilesDir)
	}
	return profiles, nil
}

// SortedJobIDs returns the IDs of all jobs, sorted.
func (s Suite) SortedJobIDs() []string {
	return slices.Sorted(maps.Keys(s.Jobs))
}

// SortedProfileNames returns the names of all profiles, sorted.
func (s Suite) SortedProfileNames() []string {
	return slices.Sorted(maps.Keys(s.Profiles))
}
