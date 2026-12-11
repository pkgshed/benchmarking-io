package report

import (
	"math"
	"strconv"
)

// Number is a float that encodes NaN and infinities as JSON null, which
// the charts treat as a gap.
type Number float64

// MarshalJSON implements json.Marshaler.
func (n Number) MarshalJSON() ([]byte, error) {
	value := float64(n)
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return []byte("null"), nil
	}
	return strconv.AppendFloat(nil, value, 'f', -1, 64), nil
}

// rounded keeps the given number of decimals, which keeps the embedded
// data small without losing anything a chart can show.
func rounded(value float64, decimals int) Number {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return Number(value)
	}
	scale := math.Pow(10, float64(decimals))
	return Number(math.Round(value*scale) / scale)
}

func roundedSeries(values []float64, decimals int) []Number {
	series := make([]Number, len(values))
	for index, value := range values {
		series[index] = rounded(value, decimals)
	}
	return series
}
