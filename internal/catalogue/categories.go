package catalogue

import "slices"

// Category describes a group of related tests in the report.
type Category struct {
	ID          string
	Title       string
	Description string
}

// Prepare is the category of jobs that set up the working set. Their
// results are shown but left out of comparison scores.
const Prepare = "prepare"

// categories lists the known categories in report order.
var categories = []Category{
	{"peak", "Peak performance", "Sequential throughput after ramp-up, and short bursts from a rested drive."},
	{"sustained", "Sustained performance", "Long runs that exhaust write caches and heat the drive. Watch for the cache cliff and throttling."},
	{"random", "Random performance", "Small-block random IOPS at QD32."},
	{"mixed", "Mixed workloads", "Interleaved reads and writes, and reads competing with a concurrent writer."},
	{"latency", "Latency", "Completion latency percentiles at low queue depth and under mixed load."},
	{"scaling", "Scalability", "Queue depth, thread count and block size sweeps."},
	{"cache", "Cache behaviour", "The same workload through the page cache and with O_DIRECT."},
	{"durability", "Flush and durability", "Writes made durable with fsync, fdatasync or O_DSYNC."},
	{"metadata", "Filesystem metadata", "File create, stat and delete rates."},
	{"trim", "Trim and discard", "Deallocation through the filesystem and the block device."},
	{Prepare, "Preparation", "Jobs that write the working set before the measured tests."},
}

// LookupCategory returns the category with the given ID. An unknown ID
// becomes a category titled with the ID itself, sorted after the known
// ones, so custom job files still show up in the report.
func LookupCategory(id string) Category {
	index := slices.IndexFunc(categories, func(c Category) bool { return c.ID == id })
	if index == -1 {
		return Category{ID: id, Title: id}
	}
	return categories[index]
}

// CategoryRank orders categories for the report. Known categories keep
// their listed order; unknown ones follow.
func CategoryRank(id string) int {
	index := slices.IndexFunc(categories, func(c Category) bool { return c.ID == id })
	if index == -1 {
		return len(categories)
	}
	return index
}
