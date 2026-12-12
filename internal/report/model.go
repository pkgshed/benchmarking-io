// Package report turns loaded runs into the run documents that the
// viewer page reads, and into CSV files.
//
// Each run becomes one RunReport. The page shows any number of them and
// compares them itself, so a report written by diskbench and run
// archives opened in the browser go through the same code.
package report

import (
	"math"
	"slices"

	"github.com/pkgshed/diskbench/internal/catalogue"
	"github.com/pkgshed/diskbench/internal/headline"
	"github.com/pkgshed/diskbench/internal/manifest"
	"github.com/pkgshed/diskbench/internal/results"
)

// SchemaVersion changes when RunReport changes incompatibly. The page
// refuses documents of a version that it cannot read. Version 2 renamed
// the label of a run to its name and added the labels.
const SchemaVersion = 2

// LabelSchemaVersion is the version that diskbench 0.1.0 wrote. It kept
// the name of a run in the label field and had no labels. The page
// still reads it.
const LabelSchemaVersion = 1

// The fact keys below name what diskbench configured or detected about a
// run. Labels share their namespace: a label may not use the key of a
// setting, and a label with the key of a detected fact is shown next to
// what diskbench detected. The comment stays apart from the block, so
// the generated TypeScript does not repeat it above every key.

const (
	// Settings of a run. Each has a flag of its own.
	FactName       = "name"
	FactProfile    = "profile"
	FactSize       = "size"
	FactIOEngine   = "ioengine"
	FactTarget     = "target"
	FactRuntime    = "runtime"
	FactRampTime   = "ramp-time"
	FactSettleTime = "settle-time"

	// What diskbench detected. Its user may know better, for example the
	// drive behind a virtual disk or the host of a container.
	FactHost       = "host"
	FactOS         = "os"
	FactKernel     = "kernel"
	FactCPU        = "cpu"
	FactMemory     = "memory"
	FactFilesystem = "filesystem"
	FactDevice     = "device"
	FactDisk       = "disk"
	FactFio        = "fio"
)

// MaxRuns caps a comparison at the eight colours of the report palette.
// A ninth run would need a ninth hue, which colour-blind readers could
// not tell from the others.
const MaxRuns = 8

// distributionPercentiles are the points of the latency distribution
// curves. Points are dropped when too few samples lie beyond them.
var distributionPercentiles = []float64{
	1, 5, 10, 20, 30, 40, 50, 60, 70, 80, 90, 95, 98, 99,
	99.5, 99.9, 99.95, 99.99, 99.995, 99.999, 99.9995, 99.9999,
}

// RunReport is everything the viewer page shows about one run. Run
// archives carry it as run-report.json.
type RunReport struct {
	SchemaVersion int `json:"schemaVersion"`
	// Tool names the diskbench that wrote the document; Run.Tool names the
	// one that ran the benchmark.
	Tool string `json:"tool"`
	// Percentiles are the latency percentiles of every percentiles list.
	Percentiles []float64       `json:"percentiles"`
	Run         RunModel        `json:"run"`
	Categories  []CategoryModel `json:"categories"`
	Tests       []TestReport    `json:"tests"`
	// Headlines hold one number per test, or per group of a multi-group
	// test, for comparisons.
	Headlines []HeadlineModel `json:"headlines"`
}

// RunModel describes one run and its setup.
type RunModel struct {
	// Name is what the page calls the run.
	Name string `json:"name"`
	// Labels are the free-text labels that the user gave the run.
	Labels map[string]string `json:"labels"`
	// Tool names the diskbench that ran the benchmark.
	Tool      string          `json:"tool"`
	Status    string          `json:"status" tstype:"'running' | 'completed' | 'interrupted'"`
	StartedAt string          `json:"startedAt"`
	DurationS Float           `json:"durationS"`
	Profile   ProfileModel    `json:"profile"`
	IOEngine  string          `json:"ioengine"`
	Target    TargetModel     `json:"target"`
	System    SystemModel     `json:"system"`
	Health    []HealthModel   `json:"health"`
	Notes     []string        `json:"notes"`
	Skipped   []SkippedModel  `json:"skipped"`
	Failed    []SkippedModel  `json:"failed"`
	Variables []VariableModel `json:"variables"`
}

type ProfileModel struct {
	Name       string            `json:"name"`
	SizeBytes  int64             `json:"sizeBytes"`
	RampTime   string            `json:"rampTime"`
	SettleTime string            `json:"settleTime"`
	Runtimes   map[string]string `json:"runtimes"`
}

type TargetModel struct {
	Kind         string      `json:"kind" tstype:"'filesystem' | 'block-device'"`
	Path         string      `json:"path"`
	FSType       string      `json:"fsType"`
	MountOptions string      `json:"mountOptions"`
	Device       string      `json:"device"`
	Disks        []DiskModel `json:"disks"`
}

type DiskModel struct {
	Name       string `json:"name"`
	Model      string `json:"model"`
	Firmware   string `json:"firmware"`
	Transport  string `json:"transport"`
	SizeBytes  int64  `json:"sizeBytes"`
	Rotational bool   `json:"rotational"`
	Scheduler  string `json:"scheduler"`
	WriteCache string `json:"writeCache"`
	Discard    bool   `json:"discard"`
}

type SystemModel struct {
	Hostname    string `json:"hostname"`
	OS          string `json:"os"`
	Kernel      string `json:"kernel"`
	CPUModel    string `json:"cpuModel"`
	CPUs        int    `json:"cpus"`
	MemoryBytes int64  `json:"memoryBytes"`
	FioVersion  string `json:"fioVersion"`
}

type HealthModel struct {
	Disk     string        `json:"disk"`
	Model    string        `json:"model"`
	Firmware string        `json:"firmware"`
	Error    string        `json:"error"`
	Changes  []ChangeModel `json:"changes"`
}

type ChangeModel struct {
	Name   string `json:"name"`
	Before Float  `json:"before"`
	After  Float  `json:"after"`
}

type SkippedModel struct {
	ID     string `json:"id"`
	Reason string `json:"reason"`
}

type VariableModel struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// CategoryModel lists the tests of a category. Rank orders categories
// when the page merges runs.
type CategoryModel struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Rank        int      `json:"rank"`
	Tests       []string `json:"tests"`
}

// TestReport is one test of a run: its description and its result.
type TestReport struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Category    string `json:"category"`
	Description string `json:"description"`
	Metric      string `json:"metric"`
	MetricKind  string `json:"metricKind" tstype:"'iops' | 'bandwidth' | 'latency'"`
	// MetricDirection is read, write, trim, sync or total.
	MetricDirection  string  `json:"metricDirection" tstype:"'read' | 'write' | 'trim' | 'sync' | 'total'"`
	MetricPercentile float64 `json:"metricPercentile"`
	Sweep            string  `json:"sweep" tstype:"'' | 'iodepth' | 'numjobs' | 'bs'"`
	// Reference is the ID of the test that this one varies, such as the
	// same I/O without an added load, or a shorter run of it, and empty
	// for a test without one. Documents from before the field lack it.
	Reference string          `json:"reference"`
	Result    TestResultModel `json:"result"`
}

// HeadlineModel is one headline number of a run. Throughput is in IOPS
// or bytes per second, latency in nanoseconds.
type HeadlineModel struct {
	TestID     string `json:"testId"`
	Title      string `json:"title"`
	Category   string `json:"category"`
	Group      string `json:"group"`
	Metric     string `json:"metric"`
	MetricKind string `json:"metricKind" tstype:"'iops' | 'bandwidth' | 'latency'"`
	Value      Float  `json:"value"`
	// At is the sweep value at which a sweep reached its best result.
	At string `json:"at"`
}

type TestResultModel struct {
	Status  string        `json:"status" tstype:"'pending' | 'completed' | 'failed' | 'skipped' | 'interrupted'"`
	Reason  string        `json:"reason"`
	Groups  []GroupModel  `json:"groups"`
	Monitor *MonitorModel `json:"monitor"`
}

type GroupModel struct {
	Name       string            `json:"name"`
	SweepValue string            `json:"sweepValue"`
	OffsetS    Float             `json:"offsetS"`
	Params     map[string]string `json:"params"`
	UserCPU    Float             `json:"userCpu"`
	SystemCPU  Float             `json:"systemCpu"`
	Directions []DirectionModel  `json:"directions"`
}

type DirectionModel struct {
	Name      string         `json:"name" tstype:"'read' | 'write' | 'trim' | 'sync'"`
	IOPS      Float          `json:"iops"`
	Bandwidth Float          `json:"bandwidth"`
	IOs       int64          `json:"ios"`
	Latency   LatencyModel   `json:"latency"`
	Timeline  *TimelineModel `json:"timeline"`
}

// LatencyModel holds latencies in nanoseconds.
type LatencyModel struct {
	Mean    Float `json:"mean"`
	Min     Float `json:"min"`
	Max     Float `json:"max"`
	StdDev  Float `json:"stdDev"`
	Samples int64 `json:"samples"`
	// Percentiles align with RunReport.Percentiles.
	Percentiles []Float `json:"percentiles"`
	// Curve holds [percentile, latency] points of the distribution.
	Curve [][2]Float `json:"curve" tstype:"CurvePoint[]"`
}

type TimelineModel struct {
	Time      []Float `json:"t"`
	IOPS      []Float `json:"iops"`
	Bandwidth []Float `json:"bandwidth"`
	// Latency holds one series per entry of RunReport.Percentiles.
	Latency  [][]Float      `json:"latency"`
	Analysis *AnalysisModel `json:"analysis"`
}

type AnalysisModel struct {
	Measure       string      `json:"measure" tstype:"'iops' | 'bandwidth'"`
	Samples       int         `json:"samples"`
	InitialMedian Float       `json:"initialMedian"`
	SteadyMedian  Float       `json:"steadyMedian"`
	SteadyP1      Float       `json:"steadyP1"`
	SteadyP99     Float       `json:"steadyP99"`
	Consistency   Float       `json:"consistency"`
	Cliff         *CliffModel `json:"cliff"`
}

type CliffModel struct {
	TimeS       Float `json:"timeS"`
	BytesBefore Float `json:"bytesBefore"`
}

type MonitorModel struct {
	Time           []Float `json:"t"`
	Util           []Float `json:"util"`
	QueueSize      []Float `json:"queueSize"`
	ReadIOPS       []Float `json:"readIops"`
	WriteIOPS      []Float `json:"writeIops"`
	ReadBandwidth  []Float `json:"readBandwidth"`
	WriteBandwidth []Float `json:"writeBandwidth"`
	ReadAwaitMs    []Float `json:"readAwaitMs"`
	WriteAwaitMs   []Float `json:"writeAwaitMs"`
	Temperature    []Float `json:"temperature"`
}

// NewRunReport builds the document of one run. Skipped tests appear only
// in the run's list of skipped jobs.
func NewRunReport(run results.Run, tool string) RunReport {
	report := RunReport{
		SchemaVersion: SchemaVersion,
		Tool:          tool,
		Percentiles:   results.TimelinePercentiles,
		Run:           runModelOf(run),
		Tests:         []TestReport{},
		Headlines:     []HeadlineModel{},
	}
	for _, test := range run.Tests {
		if test.Status == manifest.JobSkipped {
			continue
		}
		report.Tests = append(report.Tests, testReportOf(test))
		for _, measured := range headline.Of(test) {
			report.Headlines = append(report.Headlines, headlineModelOf(measured))
		}
	}
	report.Categories = categoryModelsOf(report.Tests)
	return report
}

func testReportOf(test results.Test) TestReport {
	job := test.Job
	return TestReport{
		ID:               job.ID,
		Title:            job.Title,
		Category:         job.Category,
		Description:      job.Description,
		Metric:           job.Metric.String(),
		MetricKind:       string(job.Metric.Kind),
		MetricDirection:  string(job.Metric.Direction),
		MetricPercentile: job.Metric.Percentile,
		Sweep:            string(job.Sweep),
		Reference:        job.Reference,
		Result:           testResultOf(test),
	}
}

func headlineModelOf(measured headline.Measured) HeadlineModel {
	return HeadlineModel{
		TestID:     measured.TestID,
		Title:      measured.Title,
		Category:   measured.Category,
		Group:      measured.Group,
		Metric:     measured.Metric.String(),
		MetricKind: string(measured.Metric.Kind),
		Value:      rounded(measured.Value.Value, 1),
		At:         measured.At,
	}
}

// categoryModelsOf groups the tests by category in report order. A test
// whose job file failed to load has no category and lands in "unknown".
func categoryModelsOf(tests []TestReport) []CategoryModel {
	byID := map[string]*CategoryModel{}
	var order []string
	for _, test := range tests {
		id := test.Category
		if id == "" {
			id = "unknown"
		}
		if byID[id] == nil {
			category := catalogue.LookupCategory(id)
			byID[id] = &CategoryModel{
				ID:          id,
				Title:       category.Title,
				Description: category.Description,
				Rank:        catalogue.CategoryRank(id),
			}
			order = append(order, id)
		}
		byID[id].Tests = append(byID[id].Tests, test.ID)
	}

	slices.SortStableFunc(order, func(a, b string) int {
		return catalogue.CategoryRank(a) - catalogue.CategoryRank(b)
	})
	categories := make([]CategoryModel, len(order))
	for index, id := range order {
		categories[index] = *byID[id]
	}
	return categories
}

func testResultOf(test results.Test) TestResultModel {
	result := TestResultModel{Status: string(test.Status), Reason: test.Reason, Groups: []GroupModel{}}
	for _, group := range test.Groups {
		result.Groups = append(result.Groups, groupModelOf(group))
	}
	result.Monitor = monitorModelOf(test.Monitor)
	return result
}

func groupModelOf(group results.Group) GroupModel {
	model := GroupModel{
		Name:       group.Name,
		SweepValue: group.SweepValue,
		OffsetS:    rounded(group.OffsetS, 3),
		Params:     paramsOf(group.Params),
		UserCPU:    rounded(group.UserCPU, 2),
		SystemCPU:  rounded(group.SystemCPU, 2),
		Directions: []DirectionModel{},
	}
	for _, direction := range group.Directions {
		model.Directions = append(model.Directions, directionModelOf(direction))
	}
	return model
}

func paramsOf(params results.Params) map[string]string {
	entries := map[string]string{
		"rw":        params.RW,
		"bs":        params.BlockSize,
		"iodepth":   params.IODepth,
		"numjobs":   params.NumJobs,
		"ioengine":  params.IOEngine,
		"direct":    params.Direct,
		"rwmixread": params.RWMixRead,
		"sync":      params.Sync,
	}
	for key, value := range entries {
		if value == "" {
			delete(entries, key)
		}
	}
	return entries
}

func directionModelOf(direction results.Direction) DirectionModel {
	return DirectionModel{
		Name:      string(direction.Name),
		IOPS:      rounded(direction.IOPS, 1),
		Bandwidth: rounded(direction.BandwidthBytes, 0),
		IOs:       direction.TotalIOs,
		Latency:   latencyModelOf(direction.Latency),
		Timeline:  timelineModelOf(direction.Timeline),
	}
}

func latencyModelOf(latency results.Latency) LatencyModel {
	model := LatencyModel{
		Mean:    rounded(latency.MeanNs, 0),
		Min:     rounded(latency.MinNs, 0),
		Max:     rounded(latency.MaxNs, 0),
		StdDev:  rounded(latency.StdDevNs, 0),
		Samples: latency.Samples,
		Curve:   [][2]Float{},
	}
	for _, percent := range results.TimelinePercentiles {
		model.Percentiles = append(model.Percentiles, percentileOrNaN(latency, percent))
	}
	for _, percent := range distributionPercentiles {
		// A percentile needs at least one sample above it to differ
		// from the maximum.
		samplesAbove := float64(latency.Samples) * (1 - percent/100)
		if samplesAbove < 1 {
			break
		}
		model.Curve = append(model.Curve, [2]Float{Float(percent), rounded(latency.Percentile(percent), 0)})
	}
	return model
}

func percentileOrNaN(latency results.Latency, percent float64) Float {
	if latency.Samples == 0 {
		return Float(math.NaN())
	}
	return rounded(latency.Percentile(percent), 0)
}

func timelineModelOf(timeline *results.Timeline) *TimelineModel {
	if timeline == nil {
		return nil
	}
	model := &TimelineModel{
		Time:      roundedSeries(timeline.TimeS, 3),
		IOPS:      roundedSeries(timeline.IOPS, 1),
		Bandwidth: roundedSeries(timeline.BandwidthBytes, 0),
		Analysis:  analysisModelOf(timeline.Analysis),
	}
	for _, series := range timeline.Latency {
		model.Latency = append(model.Latency, roundedSeries(series, 0))
	}
	return model
}

func analysisModelOf(analysis *results.Analysis) *AnalysisModel {
	if analysis == nil {
		return nil
	}
	model := &AnalysisModel{
		Measure:       string(analysis.Measure),
		Samples:       analysis.Samples,
		InitialMedian: rounded(analysis.InitialMedian, 1),
		SteadyMedian:  rounded(analysis.SteadyMedian, 1),
		SteadyP1:      rounded(analysis.SteadyP1, 1),
		SteadyP99:     rounded(analysis.SteadyP99, 1),
		Consistency:   rounded(analysis.Consistency, 4),
	}
	if analysis.Cliff != nil {
		model.Cliff = &CliffModel{
			TimeS:       rounded(analysis.Cliff.TimeS, 3),
			BytesBefore: rounded(analysis.Cliff.BytesBefore, 0),
		}
	}
	return model
}

func monitorModelOf(points []results.MonitorPoint) *MonitorModel {
	if len(points) == 0 {
		return nil
	}
	model := &MonitorModel{}
	for _, point := range points {
		model.Time = append(model.Time, Float(point.TimeS))
		model.Util = append(model.Util, rounded(point.UtilPercent, 1))
		model.QueueSize = append(model.QueueSize, rounded(point.QueueSize, 2))
		model.ReadIOPS = append(model.ReadIOPS, rounded(point.ReadIOPS, 1))
		model.WriteIOPS = append(model.WriteIOPS, rounded(point.WriteIOPS, 1))
		model.ReadBandwidth = append(model.ReadBandwidth, rounded(point.ReadBytesPerSec, 0))
		model.WriteBandwidth = append(model.WriteBandwidth, rounded(point.WriteBytesPerSec, 0))
		model.ReadAwaitMs = append(model.ReadAwaitMs, rounded(point.ReadAwaitMs, 3))
		model.WriteAwaitMs = append(model.WriteAwaitMs, rounded(point.WriteAwaitMs, 3))
		model.Temperature = append(model.Temperature, rounded(point.TemperatureC, 1))
	}
	return model
}
