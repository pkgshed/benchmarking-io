package labels

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParse(t *testing.T) {
	// Arrange
	pairs := []string{"raid=raid10", "os= Debian 14 ", "note=a=b", "fw.setting_1=apst-off"}

	// Act
	parsed, err := Parse(pairs)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, map[string]string{
		"raid":         "raid10",
		"os":           "Debian 14",
		"note":         "a=b",
		"fw.setting_1": "apst-off",
	}, parsed)
}

func TestParseWithoutLabels(t *testing.T) {
	// Act
	parsed, err := Parse(nil)

	// Assert
	require.NoError(t, err)
	assert.Empty(t, parsed)
	assert.NotNil(t, parsed, "an empty map encodes as {} and not as null")
}

func TestParseRejectsMissingSeparator(t *testing.T) {
	// Act
	_, err := Parse([]string{"990 Pro 2TB"})

	// Assert
	require.ErrorIs(t, err, ErrNoSeparator)
	assert.ErrorContains(t, err, `"990 Pro 2TB"`)
}

func TestParseRejectsInvalidLabels(t *testing.T) {
	tests := map[string]struct {
		pairs []string
		want  string
	}{
		"empty key":        {[]string{"=x"}, "the key is empty"},
		"uppercase key":    {[]string{"RAID=x"}, "lowercase letters"},
		"key with space":   {[]string{"my key=x"}, "lowercase letters"},
		"key ends in dash": {[]string{"raid-=x"}, "starts and ends with a letter or digit"},
		"long key":         {[]string{strings.Repeat("k", MaxKeyLength+1) + "=x"}, "want at most 63"},
		"empty value":      {[]string{"raid="}, "the value is empty"},
		"blank value":      {[]string{"raid=   "}, "the value is empty"},
		"long value":       {[]string{"raid=" + strings.Repeat("v", MaxValueLength+1)}, "want at most 256"},
		"two lines":        {[]string{"note=one\ntwo"}, "one line"},
		"repeated key":     {[]string{"raid=raid1", "raid=raid10"}, `the key "raid" is set twice`},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			// Act
			_, err := Parse(test.pairs)

			// Assert
			assert.ErrorContains(t, err, test.want)
		})
	}
}

func TestParseRejectsTooManyLabels(t *testing.T) {
	// Arrange
	pairs := make([]string, MaxCount+1)
	for index := range pairs {
		pairs[index] = "key" + strings.Repeat("x", index) + "=value"
	}

	// Act
	_, err := Parse(pairs)

	// Assert
	assert.ErrorContains(t, err, "33 labels, want at most 32")
}

func TestParseAcceptsLongestKeyAndValue(t *testing.T) {
	// Arrange
	pair := strings.Repeat("k", MaxKeyLength) + "=" + strings.Repeat("ä", MaxValueLength)

	// Act
	parsed, err := Parse([]string{pair})

	// Assert
	require.NoError(t, err)
	assert.Len(t, parsed, 1, "the value limit counts characters, not bytes")
}
