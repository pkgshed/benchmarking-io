package smart

import "testing"

// These documents are trimmed to the fields Parse reads. Their shape
// follows smartctl 7.x JSON output.
const nvmeOutput = `{
  "smartctl": {"exit_status": 0},
  "model_name": "Example NVMe 2TB",
  "firmware_version": "1B2QGXA7",
  "temperature": {"current": 41},
  "nvme_smart_health_information_log": {
    "critical_warning": 0,
    "temperature": 41,
    "available_spare": 100,
    "percentage_used": 2,
    "data_units_written": 12345678,
    "controller_busy_time": 321,
    "temperature_sensors": [41, 45]
  }
}`

const ataOutput = `{
  "smartctl": {"exit_status": 4},
  "model_name": "Example SATA SSD",
  "ata_smart_attributes": {"table": [
    {"id": 9, "name": "Power_On_Hours", "raw": {"value": 8760, "string": "8760"}},
    {"id": 241, "name": "Total_LBAs_Written", "raw": {"value": 987654321, "string": "987654321"}}
  ]}
}`

func TestParseNVMe(t *testing.T) {
	snapshot, err := Parse([]byte(nvmeOutput))
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}
	if snapshot.Model != "Example NVMe 2TB" || snapshot.TemperatureC == nil || *snapshot.TemperatureC != 41 {
		t.Errorf("snapshot = %+v", snapshot)
	}

	want := []Attribute{
		{"available_spare", 100},
		{"controller_busy_time", 321},
		{"critical_warning", 0},
		{"data_units_written", 12345678},
		{"percentage_used", 2},
		{"temperature", 41},
	}
	if len(snapshot.Attributes) != len(want) {
		t.Fatalf("attributes = %+v, want %+v", snapshot.Attributes, want)
	}
	for index := range want {
		if snapshot.Attributes[index] != want[index] {
			t.Errorf("attribute %d = %+v, want %+v", index, snapshot.Attributes[index], want[index])
		}
	}
}

func TestParseATA(t *testing.T) {
	snapshot, err := Parse([]byte(ataOutput))
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}
	if snapshot.TemperatureC != nil {
		t.Errorf("temperature = %v, want none", *snapshot.TemperatureC)
	}
	if len(snapshot.Attributes) != 2 || snapshot.Attributes[1] != (Attribute{"Total_LBAs_Written", 987654321}) {
		t.Errorf("attributes = %+v", snapshot.Attributes)
	}
}

func TestCheckReadable(t *testing.T) {
	if err := checkReadable([]byte(ataOutput)); err != nil {
		t.Errorf("exit status 4 must count as readable: %v", err)
	}

	denied := `{"smartctl": {"exit_status": 2, "messages": [{"string": "Permission denied"}]}}`
	if err := checkReadable([]byte(denied)); err == nil {
		t.Error("exit status 2 must count as unreadable")
	}
	if err := checkReadable([]byte("not json")); err == nil {
		t.Error("invalid output must be an error")
	}
}

func TestCompare(t *testing.T) {
	before := Snapshot{Attributes: []Attribute{{"data_units_written", 100}, {"temperature", 35}, {"gone", 1}}}
	after := Snapshot{Attributes: []Attribute{{"temperature", 52}, {"data_units_written", 180}}}

	got := Compare(before, after)
	want := []Change{
		{Name: "data_units_written", Before: 100, After: 180},
		{Name: "temperature", Before: 35, After: 52},
	}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("Compare = %+v, want %+v", got, want)
	}
}
