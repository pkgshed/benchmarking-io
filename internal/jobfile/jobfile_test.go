package jobfile

import (
	"slices"
	"strings"
	"testing"
	"time"
)

const sweepJob = `# diskbench:title       = Queue depth scaling
# diskbench:category    = scaling
# diskbench:metric      = read.iops
# diskbench:sweep       = iodepth
# diskbench:description = Random reads at rising queue depth.

[global]
filename=${TARGET}
time_based=1
runtime=${POINT_RUNTIME}
ramp_time=${RAMP_TIME}

; A comment in fio's other style.
[qd1]
iodepth=1

[qd4]
stonewall
iodepth=4
numjobs=2
`

const concurrentJob = `# diskbench:title    = Read under write
# diskbench:category = mixed
# diskbench:metric   = read.p99.9

[global]
filename=${TARGET}
runtime=60

[reader]
rw=randread

[writer]
new_group
rw=write
numjobs=3

[follow-up]
stonewall
rw=read
`

func TestParseReadsHeader(t *testing.T) {
	job, err := Parse("scaling/qd", []byte(sweepJob))
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}

	if job.Title != "Queue depth scaling" || job.Category != "scaling" {
		t.Errorf("title and category = %q, %q", job.Title, job.Category)
	}
	if job.Description != "Random reads at rising queue depth." {
		t.Errorf("description = %q", job.Description)
	}
	if job.Metric != (Metric{Direction: Read, Kind: IOPS}) {
		t.Errorf("metric = %+v", job.Metric)
	}
	if job.Sweep != SweepIODepth || job.Requires != AnyTarget {
		t.Errorf("sweep and requirement = %q, %q", job.Sweep, job.Requires)
	}

	wantSections := []string{"global", "qd1", "qd4"}
	var gotSections []string
	for _, section := range job.Sections {
		gotSections = append(gotSections, section.Name)
	}
	if !slices.Equal(gotSections, wantSections) {
		t.Errorf("sections = %v, want %v", gotSections, wantSections)
	}

	wantVariables := []string{"POINT_RUNTIME", "RAMP_TIME", "TARGET"}
	if got := job.Variables(); !slices.Equal(got, wantVariables) {
		t.Errorf("variables = %v, want %v", got, wantVariables)
	}
}

func TestParseRejectsBrokenHeaders(t *testing.T) {
	body := "\n[job]\nrw=read\n"
	tests := map[string]string{
		"missing metric":   "# diskbench:title = T\n# diskbench:category = c\n",
		"unknown key":      "# diskbench:title = T\n# diskbench:category = c\n# diskbench:metric = read.iops\n# diskbench:metrik = x\n",
		"repeated key":     "# diskbench:title = T\n# diskbench:title = U\n# diskbench:category = c\n# diskbench:metric = read.iops\n",
		"bad sweep":        "# diskbench:title = T\n# diskbench:category = c\n# diskbench:metric = read.iops\n# diskbench:sweep = rw\n",
		"bad requirement":  "# diskbench:title = T\n# diskbench:category = c\n# diskbench:metric = read.iops\n# diskbench:requires = nfs\n",
		"bad metric":       "# diskbench:title = T\n# diskbench:category = c\n# diskbench:metric = read.speed\n",
		"global only":      "# diskbench:title = T\n# diskbench:category = c\n# diskbench:metric = read.iops\n[global]\nrw=read\n",
		"option no header": "# diskbench:title = T\n# diskbench:category = c\n# diskbench:metric = read.iops\nrw=read\n[job]\n",
	}
	for name, header := range tests {
		source := header
		if !strings.Contains(header, "[") {
			source += body
		}
		if _, err := Parse("test/"+name, []byte(source)); err == nil {
			t.Errorf("%s: Parse succeeded, want an error", name)
		}
	}
}

func TestParseMetric(t *testing.T) {
	tests := map[string]Metric{
		"read.iops":       {Direction: Read, Kind: IOPS},
		"write.bandwidth": {Direction: Write, Kind: Bandwidth},
		"total.iops":      {Direction: Total, Kind: IOPS},
		"sync.p99":        {Direction: Sync, Kind: Latency, Percentile: 99},
		"read.p99.9":      {Direction: Read, Kind: Latency, Percentile: 99.9},
	}
	for text, want := range tests {
		got, err := ParseMetric(text)
		if err != nil {
			t.Errorf("ParseMetric(%q) returned error: %v", text, err)
			continue
		}
		if got != want {
			t.Errorf("ParseMetric(%q) = %+v, want %+v", text, got, want)
		}
		if got.String() != text {
			t.Errorf("ParseMetric(%q).String() = %q", text, got.String())
		}
	}

	for _, text := range []string{"read", "up.iops", "sync.iops", "total.p99", "read.p100", "read.px"} {
		if _, err := ParseMetric(text); err == nil {
			t.Errorf("ParseMetric(%q) succeeded, want an error", text)
		}
	}
}

func TestCheckVariables(t *testing.T) {
	job, err := Parse("scaling/qd", []byte(sweepJob))
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}

	err = job.CheckVariables(map[string]string{"TARGET": "/dev/null"})
	if err == nil || !strings.Contains(err.Error(), "${POINT_RUNTIME}, ${RAMP_TIME}") {
		t.Errorf("CheckVariables error = %v, want both missing variables named", err)
	}

	complete := map[string]string{"TARGET": "/dev/null", "POINT_RUNTIME": "20", "RAMP_TIME": "5"}
	if err := job.CheckVariables(complete); err != nil {
		t.Errorf("CheckVariables with all variables returned error: %v", err)
	}
}

func TestLayoutOfSweep(t *testing.T) {
	job, err := Parse("scaling/qd", []byte(sweepJob))
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}

	layout, err := job.Layout(map[string]string{"TARGET": "/dev/null", "POINT_RUNTIME": "20", "RAMP_TIME": "5"})
	if err != nil {
		t.Fatalf("Layout returned error: %v", err)
	}

	want := []Group{
		{ID: 0, Sections: []string{"qd1"}, Clones: 1, FirstLog: 1, Stage: 0},
		{ID: 1, Sections: []string{"qd4"}, Clones: 2, FirstLog: 2, Stage: 1},
	}
	assertGroups(t, layout.Groups, want)

	bounded, unbounded := layout.Estimate()
	if bounded != 50*time.Second || unbounded != 0 {
		t.Errorf("Estimate = %v, %d unbounded; want 50s, 0", bounded, unbounded)
	}
}

func TestLayoutOfConcurrentGroups(t *testing.T) {
	job, err := Parse("mixed/interference", []byte(concurrentJob))
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}

	layout, err := job.Layout(map[string]string{"TARGET": "/dev/null"})
	if err != nil {
		t.Fatalf("Layout returned error: %v", err)
	}

	want := []Group{
		{ID: 0, Sections: []string{"reader"}, Clones: 1, FirstLog: 1, Stage: 0},
		{ID: 1, Sections: []string{"writer"}, Clones: 3, FirstLog: 2, Stage: 0},
		{ID: 2, Sections: []string{"follow-up"}, Clones: 1, FirstLog: 5, Stage: 1},
	}
	assertGroups(t, layout.Groups, want)

	if len(layout.Stages) != 2 {
		t.Fatalf("stages = %+v, want 2", layout.Stages)
	}
	bounded, unbounded := layout.Estimate()
	if bounded != 120*time.Second || unbounded != 0 {
		t.Errorf("Estimate = %v, %d unbounded; want 2m0s, 0", bounded, unbounded)
	}

	group, found := layout.GroupOf("writer")
	if !found || group.ID != 1 {
		t.Errorf("GroupOf(writer) = %+v, %v", group, found)
	}
}

func TestLayoutOfSizeBoundJob(t *testing.T) {
	source := "# diskbench:title = Fill\n# diskbench:category = prepare\n# diskbench:metric = write.bandwidth\n[fill]\nrw=write\n"
	job, err := Parse("prepare/fill", []byte(source))
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}

	layout, err := job.Layout(nil)
	if err != nil {
		t.Fatalf("Layout returned error: %v", err)
	}
	if _, unbounded := layout.Estimate(); unbounded != 1 {
		t.Errorf("unbounded stages = %d, want 1", unbounded)
	}
}

func TestLayoutRejectsBadNumbers(t *testing.T) {
	header := "# diskbench:title = T\n# diskbench:category = c\n# diskbench:metric = read.iops\n"
	for name, body := range map[string]string{
		"numjobs":  "[job]\nnumjobs=many\n",
		"runtime":  "[job]\nruntime=soon\n",
		"zero job": "[job]\nnumjobs=0\n",
	} {
		job, err := Parse("test/"+name, []byte(header+body))
		if err != nil {
			t.Fatalf("%s: Parse returned error: %v", name, err)
		}
		if _, err := job.Layout(nil); err == nil {
			t.Errorf("%s: Layout succeeded, want an error", name)
		}
	}
}

func TestParseFioDuration(t *testing.T) {
	tests := map[string]time.Duration{
		"60":    time.Minute,
		"90s":   90 * time.Second,
		"5m":    5 * time.Minute,
		"500ms": 500 * time.Millisecond,
		"1h":    time.Hour,
	}
	for text, want := range tests {
		got, err := ParseFioDuration(text)
		if err != nil || got != want {
			t.Errorf("ParseFioDuration(%q) = %v, %v; want %v", text, got, err, want)
		}
	}
	if _, err := ParseFioDuration("1.5m"); err == nil {
		t.Error("ParseFioDuration(1.5m) succeeded, want an error")
	}
}

func assertGroups(t *testing.T, got, want []Group) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("groups = %+v, want %+v", got, want)
	}
	for index := range want {
		if !slices.Equal(got[index].Sections, want[index].Sections) ||
			got[index].ID != want[index].ID ||
			got[index].Clones != want[index].Clones ||
			got[index].FirstLog != want[index].FirstLog ||
			got[index].Stage != want[index].Stage {
			t.Errorf("group %d = %+v, want %+v", index, got[index], want[index])
		}
	}
}
