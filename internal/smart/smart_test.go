package smart

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The fixtures are trimmed to the fields Parse reads. Their shape follows
// smartctl 7.x JSON output.
func readFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	require.NoError(t, err)
	return data
}

func TestParseNVMe(t *testing.T) {
	// Arrange
	data := readFixture(t, "nvme.json")

	// Act
	snapshot, err := Parse(data)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, "Example NVMe 2TB", snapshot.Model)
	assert.Equal(t, "1B2QGXA7", snapshot.Firmware)
	require.NotNil(t, snapshot.TemperatureC)
	assert.InDelta(t, 41, *snapshot.TemperatureC, 0)
	assert.Equal(t, []Attribute{
		{"available_spare", 100},
		{"controller_busy_time", 321},
		{"critical_warning", 0},
		{"data_units_written", 12345678},
		{"percentage_used", 2},
		{"temperature", 41},
	}, snapshot.Attributes, "numeric fields sorted by name, arrays left out")
}

func TestParseATA(t *testing.T) {
	// Arrange
	data := readFixture(t, "ata.json")

	// Act
	snapshot, err := Parse(data)

	// Assert
	require.NoError(t, err)
	assert.Nil(t, snapshot.TemperatureC)
	assert.Equal(t, []Attribute{
		{"Power_On_Hours", 8760},
		{"Total_LBAs_Written", 987654321},
	}, snapshot.Attributes)
}

func TestCheckReadable(t *testing.T) {
	tests := []struct {
		name     string
		data     []byte
		readable bool
	}{
		{"exit status 4 reports old errors only", readFixture(t, "ata.json"), true},
		{"exit status 2 cannot open the device", readFixture(t, "permission-denied.json"), false},
		{"output is not JSON", []byte("not json"), false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// Act
			err := checkReadable(test.data)

			// Assert
			if test.readable {
				assert.NoError(t, err)
			} else {
				assert.Error(t, err)
			}
		})
	}
}

func TestCheckReadableNamesTheReason(t *testing.T) {
	// Arrange
	data := readFixture(t, "permission-denied.json")

	// Act
	err := checkReadable(data)

	// Assert
	assert.ErrorContains(t, err, "Permission denied")
}

func TestCompare(t *testing.T) {
	// Arrange
	before := Snapshot{Attributes: []Attribute{{"data_units_written", 100}, {"temperature", 35}, {"gone", 1}}}
	after := Snapshot{Attributes: []Attribute{{"temperature", 52}, {"data_units_written", 180}}}

	// Act
	changes := Compare(before, after)

	// Assert
	assert.Equal(t, []Change{
		{Name: "data_units_written", Before: 100, After: 180},
		{Name: "temperature", Before: 35, After: 52},
	}, changes)
}
