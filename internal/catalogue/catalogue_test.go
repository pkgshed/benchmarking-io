package catalogue

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/pkgshed/benchmarking-io/internal/jobfile"
	"github.com/pkgshed/benchmarking-io/internal/profile"
	"github.com/pkgshed/benchmarking-io/suite"
)

// builtinVariables mirrors what the runner defines for a filesystem
// target, so the test catches job files that use anything else.
func builtinVariables(p profile.Profile) map[string]string {
	variables := p.Variables()
	variables["TARGET"] = "/mnt/test/diskbench.data"
	variables["SIZE"] = "1073741824"
	variables["META_DIR"] = "/mnt/test/diskbench-meta"
	variables["IOENGINE"] = "libaio"
	return variables
}

func TestBuiltinSuiteLoads(t *testing.T) {
	loaded, err := Load(suite.Files)
	if err != nil {
		t.Fatalf("Load(builtin) returned error: %v", err)
	}

	for _, name := range []string{"quick", "standard", "full"} {
		if _, present := loaded.Profiles[name]; !present {
			t.Errorf("profile %s is missing", name)
		}
	}

	full := loaded.Profiles["full"]
	if len(full.Jobs) != len(loaded.Jobs) {
		t.Errorf("full profile runs %d jobs, the suite has %d", len(full.Jobs), len(loaded.Jobs))
	}

	variables := builtinVariables(full)
	for _, id := range loaded.SortedJobIDs() {
		job := loaded.Jobs[id]
		if err := job.CheckVariables(variables); err != nil {
			t.Errorf("%v", err)
		}
		if CategoryRank(job.Category) == len(categories) {
			t.Errorf("job %s uses unknown category %q", id, job.Category)
		}
		if !strings.HasPrefix(id, job.Category+"/") {
			t.Errorf("job %s lives outside the directory of its category %q", id, job.Category)
		}
		if _, err := job.Layout(variables); err != nil {
			t.Errorf("job %s layout: %v", id, err)
		}
	}
}

func TestBuiltinSweepsVaryTheirOption(t *testing.T) {
	loaded, err := Load(suite.Files)
	if err != nil {
		t.Fatalf("Load(builtin) returned error: %v", err)
	}

	for _, id := range loaded.SortedJobIDs() {
		job := loaded.Jobs[id]
		if job.Sweep == jobfile.NoSweep {
			continue
		}
		for _, section := range job.Sections {
			if section.IsGlobal() {
				continue
			}
			if !sectionSets(section, string(job.Sweep)) {
				t.Errorf("job %s section [%s] does not set the swept option %s", id, section.Name, job.Sweep)
			}
		}
	}
}

func sectionSets(section jobfile.Section, key string) bool {
	for _, option := range section.Options {
		if option.Key == key {
			return true
		}
	}
	return false
}

func TestLoadRejectsUnknownProfileJob(t *testing.T) {
	fsys := fstest.MapFS{
		"jobs/random/a.fio": {Data: []byte("# diskbench:title = A\n# diskbench:category = random\n# diskbench:metric = read.iops\n[a]\nrw=randread\n")},
		"profiles/p.json": {Data: []byte(`{"description": "", "size": "1GiB", "ramp_time": "0s", "settle_time": "0s",
			"runtime": {"burst": "1s", "point": "1s", "standard": "1s", "medium": "1s", "sustained": "1s"},
			"jobs": ["random/a", "random/b"]}`)},
	}
	_, err := Load(fsys)
	if err == nil || !strings.Contains(err.Error(), "unknown job random/b") {
		t.Errorf("Load error = %v, want unknown job random/b", err)
	}
}

func TestLookupCategory(t *testing.T) {
	if got := LookupCategory("random"); got.Title != "Random performance" {
		t.Errorf("LookupCategory(random).Title = %q", got.Title)
	}
	if got := LookupCategory("custom"); got.Title != "custom" {
		t.Errorf("LookupCategory(custom).Title = %q", got.Title)
	}
	if CategoryRank("peak") >= CategoryRank("custom") {
		t.Error("known categories must sort before unknown ones")
	}
}
