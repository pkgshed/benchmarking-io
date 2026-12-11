package fio

import (
	"fmt"
	"slices"
)

// fio keeps latencies in a log-linear histogram: 29 groups of 64 buckets,
// where each group doubles the bucket width of the previous one. These
// constants mirror FIO_IO_U_PLAT_BITS and friends in fio's stat.h.
const (
	histogramBits   = 6
	histogramValues = 1 << histogramBits
	histogramGroups = 29
	// HistogramBuckets is the number of buckets in a full-resolution fio
	// histogram.
	HistogramBuckets = histogramGroups * histogramValues
)

// Bucket is one non-empty histogram bucket.
type Bucket struct {
	// LatencyNs is the representative latency of the bucket.
	LatencyNs float64
	Count     uint64
}

// Histogram is a latency distribution as buckets sorted by latency.
type Histogram []Bucket

func (h Histogram) sort() {
	slices.SortFunc(h, func(a, b Bucket) int {
		switch {
		case a.LatencyNs < b.LatencyNs:
			return -1
		case a.LatencyNs > b.LatencyNs:
			return 1
		}
		return 0
	})
}

// Total returns the number of samples.
func (h Histogram) Total() uint64 {
	var total uint64
	for _, bucket := range h {
		total += bucket.Count
	}
	return total
}

// Percentile returns the latency below which the given percentage of
// samples fall, computed like fio: the first bucket at which the running
// count reaches the percentage of all samples. It returns 0 for an empty
// histogram.
func (h Histogram) Percentile(percent float64) float64 {
	total := h.Total()
	if total == 0 {
		return 0
	}

	threshold := percent / 100 * float64(total)
	var running uint64
	for _, bucket := range h {
		running += bucket.Count
		if float64(running) >= threshold {
			return bucket.LatencyNs
		}
	}
	return h[len(h)-1].LatencyNs
}

// Mean returns the mean of the bucket latencies weighted by their counts.
func (h Histogram) Mean() float64 {
	total := h.Total()
	if total == 0 {
		return 0
	}

	var sum float64
	for _, bucket := range h {
		sum += bucket.LatencyNs * float64(bucket.Count)
	}
	return sum / float64(total)
}

// Merge returns the bucket-wise sum of histograms, for example of the
// clones of one reporting group.
func Merge(histograms ...Histogram) Histogram {
	counts := map[float64]uint64{}
	for _, histogram := range histograms {
		for _, bucket := range histogram {
			counts[bucket.LatencyNs] += bucket.Count
		}
	}

	merged := make(Histogram, 0, len(counts))
	for latency, count := range counts {
		merged = append(merged, Bucket{LatencyNs: latency, Count: count})
	}
	merged.sort()
	return merged
}

// BucketValue returns the representative latency in nanoseconds of the
// full-resolution bucket at index, as fio's plat_idx_to_val computes it:
// the middle of the bucket's range, or the value itself in the first two
// groups, whose buckets are one nanosecond wide.
func BucketValue(index int) float64 {
	if index < histogramValues<<1 {
		return float64(index)
	}
	return bucketEdge(index, 0.5)
}

// bucketEdge returns a point inside the range of a full-resolution
// bucket: 0 is its lower edge, 1 its upper edge.
func bucketEdge(index int, edge float64) float64 {
	// The first two groups have a width of one, so bucket i covers
	// [i, i+1).
	if index < histogramValues<<1 {
		return float64(index) + edge
	}

	errorBits := (index >> histogramBits) - 1
	base := float64(uint64(1) << (errorBits + histogramBits))
	position := float64(index % histogramValues)
	return base + (position+edge)*float64(uint64(1)<<errorBits)
}

// coarseBucketValue returns the middle of a bucket in a histogram log
// written with log_hist_coarseness, where each bucket merges 2^coarseness
// full-resolution buckets.
//
// fio's fiologparser_hist.py takes the upper edge of the bucket after
// the merged range, which shifts the middle up by half a bucket. This
// takes the upper edge of the last merged bucket instead.
func coarseBucketValue(index, coarseness int) float64 {
	if coarseness == 0 {
		return BucketValue(index)
	}

	stride := 1 << coarseness
	first := index * stride
	lower := bucketEdge(first, 0)
	upper := bucketEdge(first+stride-1, 1)
	return lower + (upper-lower)/2
}

// coarsenessOf derives the log_hist_coarseness of a histogram log line
// from its number of buckets.
func coarsenessOf(buckets int) (int, error) {
	for coarseness := 0; coarseness <= 6; coarseness++ {
		if HistogramBuckets>>coarseness == buckets {
			return coarseness, nil
		}
	}
	return 0, fmt.Errorf("histogram has %d buckets, want %d shifted right by 0 to 6", buckets, HistogramBuckets)
}
