package profile

import (
	"strings"
	"testing"
	"time"

	"github.com/pkgshed/benchmarking-io/internal/units"
)

const validProfile = `{
  "description": "Short.",
  "size": "4GiB",
  "ramp_time": "2s",
  "settle_time": "0s",
  "runtime": {"burst": "10s", "point": "5s", "standard": "15s", "medium": "1m", "sustained": "3m"},
  "jobs": ["prepare/fill", "random/randread-4k-qd32"]
}`

func TestParse(t *testing.T) {
	profile, err := Parse("quick", []byte(validProfile))
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}

	if profile.Name != "quick" || profile.Size != 4*units.Bytes(1<<30) {
		t.Errorf("name and size = %q, %d", profile.Name, profile.Size)
	}
	if profile.Runtimes[Sustained] != 3*time.Minute || profile.RampTime != 2*time.Second {
		t.Errorf("runtimes = %v, ramp = %v", profile.Runtimes, profile.RampTime)
	}

	variables := profile.Variables()
	want := map[string]string{
		"RAMP_TIME":         "2",
		"BURST_RUNTIME":     "10",
		"POINT_RUNTIME":     "5",
		"RUNTIME":           "15",
		"MEDIUM_RUNTIME":    "60",
		"SUSTAINED_RUNTIME": "180",
	}
	for name, value := range want {
		if variables[name] != value {
			t.Errorf("variable %s = %q, want %q", name, variables[name], value)
		}
	}
}

func TestParseRejectsInvalidProfiles(t *testing.T) {
	tests := map[string]struct{ from, to string }{
		"unknown field":     {`"jobs"`, `"extra": 1, "jobs"`},
		"missing class":     {`"burst": "10s", `, ``},
		"unknown class":     {`"burst"`, `"blast"`},
		"fractional second": {`"point": "5s"`, `"point": "1.5s"`},
		"zero runtime":      {`"point": "5s"`, `"point": "0s"`},
		"repeated job":      {`"random/randread-4k-qd32"`, `"prepare/fill"`},
		"bad size":          {`"4GiB"`, `"four"`},
	}
	for name, test := range tests {
		data := strings.Replace(validProfile, test.from, test.to, 1)
		if data == validProfile {
			t.Fatalf("%s: replacement did not apply", name)
		}
		if _, err := Parse("broken", []byte(data)); err == nil {
			t.Errorf("%s: Parse succeeded, want an error", name)
		}
	}
}

func TestRuntimeClassVariable(t *testing.T) {
	if got := Standard.Variable(); got != "RUNTIME" {
		t.Errorf("Standard.Variable() = %q", got)
	}
	if got := Sustained.Variable(); got != "SUSTAINED_RUNTIME" {
		t.Errorf("Sustained.Variable() = %q", got)
	}
	if _, err := ParseRuntimeClass("long"); err == nil {
		t.Error("ParseRuntimeClass(long) succeeded, want an error")
	}
}
