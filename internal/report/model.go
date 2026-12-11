// Package report turns loaded runs into an offline HTML report, a JSON
// document with the same data, and CSV files.
package report

import (
	"math"
	"slices"
	"time"

	"github.com/pkgshed/benchmarking-io/internal/catalogue"
	"github.com/pkgshed/benchmarking-io/internal/compare"
	"github.com/pkgshed/benchmarking-io/internal/manifest"
	"github.com/pkgshed/benchmarking-io/internal/results"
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

// Model is the document the report page renders. Its JSON form is
// embedded in the HTML and written as report.json.
type Model struct {
	Title       string          `json:"title"`
	GeneratedAt string          `json:"generatedAt"`
	Tool        string          `json:"tool"`
	Percentiles []float64       `json:"percentiles"`
	Runs        []RunModel      `json:"runs"`
	Categories  []CategoryModel `json:"categories"`
	Tests       []TestModel     `json:"tests"`
	Comparison  ComparisonModel `json:"comparison"`
}

// RunModel describes one run and its setup.
type RunModel struct {
	Label     string          `json:"label"`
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

// CategoryModel lists the tests of a category in report order.
type CategoryModel struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Tests       []string `json:"tests"`
}

// TestModel is a test across all runs.
type TestModel struct {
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
	// Groups is the union of the group names of all runs, in order.
	Groups []string `json:"groups"`
	// Results has one element per run, null where a run lacks the test.
	Results []*TestResultModel `json:"results" tstype:"(TestResultModel | null)[]"`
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
	// Percentiles align with Model.Percentiles.
	Percentiles []Float `json:"percentiles"`
	// Curve holds [percentile, latency] points of the distribution.
	Curve [][2]Float `json:"curve" tstype:"CurvePoint[]"`
}

type TimelineModel struct {
	Time      []Float `json:"t"`
	IOPS      []Float `json:"iops"`
	Bandwidth []Float `json:"bandwidth"`
	// Latency holds one series per entry of Model.Percentiles.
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

type ComparisonModel struct {
	Baseline int          `json:"baseline"`
	Entries  []EntryModel `json:"entries"`
	Scores   []ScoreModel `json:"scores"`
}

type EntryModel struct {
	TestID     string        `json:"testId"`
	Title      string        `json:"title"`
	Category   string        `json:"category"`
	Group      string        `json:"group"`
	Metric     string        `json:"metric"`
	MetricKind string        `json:"metricKind" tstype:"'iops' | 'bandwidth' | 'latency'"`
	Values     []*ValueModel `json:"values" tstype:"(ValueModel | null)[]"`
	Ratios     []*Float      `json:"ratios" tstype:"(number | null)[]"`
}

type ValueModel struct {
	Value Float  `json:"value"`
	At    string `json:"at"`
}

type ScoreModel struct {
	Overall    Float                `json:"overall"`
	Entries    int                  `json:"entries"`
	Categories []CategoryScoreModel `json:"categories"`
}

type CategoryScoreModel struct {
	Category string `json:"category"`
	Title    string `json:"title"`
	Score    Float  `json:"score"`
	Entries  int    `json:"entries"`
}

// NewModel builds the report document. runs must hold between one and
// MaxRuns runs; baseline indexes the run the others are compared with.
func NewModel(runs []results.Run, baseline int, tool string, generatedAt time.Time) Model {
	model := Model{
		Title:       titleOf(runs),
		GeneratedAt: generatedAt.UTC().Format(time.RFC3339),
		Tool:        tool,
		Percentiles: results.TimelinePercentiles,
	}
	for _, run := range runs {
		model.Runs = append(model.Runs, runModelOf(run))
	}
	model.Tests = testModelsOf(runs)
	model.Categories = categoryModelsOf(model.Tests)
	model.Comparison = comparisonModelOf(compare.Compare(runs, baseline))
	return model
}

func titleOf(runs []results.Run) string {
	if len(runs) == 1 {
		return "Disk benchmark: " + runs[0].Manifest.Label
	}
	return "Disk benchmark comparison"
}

// testModelsOf merges the tests of all runs by ID, keeping the order in
// which they first appear.
func testModelsOf(runs []results.Run) []TestModel {
	var tests []TestModel
	positions := map[string]int{}

	for runIndex, run := range runs {
		for _, test := range run.Tests {
			if test.Status == manifest.JobSkipped {
				continue
			}
			position, known := positions[test.Job.ID]
			if !known {
				position = len(tests)
				positions[test.Job.ID] = position
				tests = append(tests, newTestModel(test, len(runs)))
			}
			model := &tests[position]
			model.adopt(test)
			model.Results[runIndex] = testResultOf(test)
		}
	}
	return tests
}

func newTestModel(test results.Test, runCount int) TestModel {
	return TestModel{ID: test.Job.ID, Groups: []string{}, Results: make([]*TestResultModel, runCount)}
}

// adopt takes the job description from the first run that has one; a
// failed job may lack it.
func (m *TestModel) adopt(test results.Test) {
	if m.Title == "" && test.Job.Title != "" {
		job := test.Job
		m.Title, m.Category, m.Description = job.Title, job.Category, job.Description
		m.Metric, m.MetricKind = job.Metric.String(), string(job.Metric.Kind)
		m.MetricDirection, m.MetricPercentile = string(job.Metric.Direction), job.Metric.Percentile
		m.Sweep = string(job.Sweep)
	}
	for _, group := range test.Groups {
		if !slices.Contains(m.Groups, group.Name) {
			m.Groups = append(m.Groups, group.Name)
		}
	}
}

func categoryModelsOf(tests []TestModel) []CategoryModel {
	byID := map[string]*CategoryModel{}
	var order []string
	for _, test := range tests {
		id := test.Category
		if id == "" {
			id = "unknown"
		}
		if byID[id] == nil {
			category := catalogue.LookupCategory(id)
			byID[id] = &CategoryModel{ID: id, Title: category.Title, Description: category.Description}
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

func testResultOf(test results.Test) *TestResultModel {
	result := &TestResultModel{Status: string(test.Status), Reason: test.Reason, Groups: []GroupModel{}}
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

func comparisonModelOf(comparison compare.Comparison) ComparisonModel {
	model := ComparisonModel{Baseline: comparison.Baseline, Entries: []EntryModel{}, Scores: []ScoreModel{}}
	for _, entry := range comparison.Entries {
		entryModel := EntryModel{
			TestID:     entry.TestID,
			Title:      entry.Title,
			Category:   entry.Category,
			Group:      entry.Group,
			Metric:     entry.Metric.String(),
			MetricKind: string(entry.Metric.Kind),
		}
		for _, value := range entry.Values {
			var valueModel *ValueModel
			if value != nil {
				valueModel = &ValueModel{Value: rounded(value.Value, 1), At: value.At}
			}
			entryModel.Values = append(entryModel.Values, valueModel)
		}
		for _, ratio := range entry.Ratios {
			var ratioModel *Float
			if ratio != nil {
				number := rounded(*ratio, 4)
				ratioModel = &number
			}
			entryModel.Ratios = append(entryModel.Ratios, ratioModel)
		}
		model.Entries = append(model.Entries, entryModel)
	}

	for _, score := range comparison.Scores {
		scoreModel := ScoreModel{Overall: rounded(score.Overall, 4), Entries: score.Entries, Categories: []CategoryScoreModel{}}
		for _, category := range score.Categories {
			scoreModel.Categories = append(scoreModel.Categories, CategoryScoreModel{
				Category: category.Category,
				Title:    catalogue.LookupCategory(category.Category).Title,
				Score:    rounded(category.Score, 4),
				Entries:  category.Entries,
			})
		}
		model.Scores = append(model.Scores, scoreModel)
	}
	return model
}
