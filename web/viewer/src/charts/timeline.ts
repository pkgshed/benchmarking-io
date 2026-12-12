// Timelines of one test. They share one time axis from zero to the last
// sample, so rows line up and a connected zoom moves them together.
import * as format from '../format';
import {
  type DirectionName,
  directionOf,
  groupOf,
  type Measure,
  type RunIndex,
  resultOf,
  timelineEnd,
} from '../model/access';
import type { AnalysisModel, Float, MonitorModel, TimelineModel } from '../model/generated';
import type { TestModel } from '../model/view';
import type { ChartOption, LineSeriesOption } from './echarts';
import {
  axisTooltip,
  baseOption,
  type ChartInputs,
  coordinate,
  latencyAxis,
  lineSeries,
  valueAxis,
  verticalMarker,
  zoomControls,
  zoomGrid,
} from './parts';

/** The shared time axis of a test: seconds, or minutes:seconds when long. */
export interface TimeAxis {
  readonly end: number;
  readonly format: (seconds: Float | undefined) => string;
}

export function timeAxisOf(test: TestModel): TimeAxis {
  const end = timelineEnd(test);
  return { end, format: end >= 120 ? format.clock : format.seconds };
}

const timeOption = (inputs: ChartInputs, axis: TimeAxis): ChartOption => ({
  ...baseOption(inputs),
  grid: zoomGrid,
  xAxis: valueAxis(inputs, { formatter: axis.format, min: 0, max: axis.end }),
  dataZoom: zoomControls(inputs),
});

interface RunTimeline {
  readonly run: RunIndex;
  readonly timeline: TimelineModel;
}

function timelinesOf(inputs: ChartInputs, test: TestModel, groupName: string, direction: DirectionName): RunTimeline[] {
  return inputs.visibleRuns.flatMap((run) => {
    const timeline = directionOf(groupOf(resultOf(test, run), groupName), direction)?.timeline;
    return timeline && timeline.t.length > 1 ? [{ run, timeline }] : [];
  });
}

/** Whether any run logged at least two intervals for the direction. */
export const hasTimeline = (test: TestModel, groupName: string, direction: DirectionName): boolean =>
  test.results.some((result) => (directionOf(groupOf(result, groupName), direction)?.timeline?.t.length ?? 0) > 1);

/** Marks where throughput dropped for good, for example at a cache cliff. */
function cliffMarker(inputs: ChartInputs, analysis: AnalysisModel | null): LineSeriesOption['markLine'] {
  const cliff = analysis?.cliff;
  if (!cliff || !format.isNumber(cliff.timeS)) {
    return undefined;
  }
  return {
    ...verticalMarker(inputs, cliff.timeS, `drop after ${format.decimalBytes(cliff.bytesBefore)}`),
    label: {
      formatter: `drop after ${format.decimalBytes(cliff.bytesBefore)}`,
      color: inputs.chrome.ink2,
      position: 'insideEndTop',
    },
  };
}

export function throughputTimelineOption(
  inputs: ChartInputs,
  test: TestModel,
  groupName: string,
  direction: DirectionName,
  measure: Measure,
  axis: TimeAxis,
): ChartOption {
  return {
    ...timeOption(inputs, axis),
    yAxis: valueAxis(inputs, { formatter: measure.axis, min: 0 }),
    tooltip: axisTooltip(
      inputs,
      (first) => axis.format(coordinate(first, 0)),
      (params) => measure.text(coordinate(params, 1)),
    ),
    series: timelinesOf(inputs, test, groupName, direction).map(({ run, timeline }) =>
      lineSeries(
        inputs,
        run,
        timeline.t.map((time, index) => [time, measure.series(timeline)[index] ?? null]),
        { markLine: cliffMarker(inputs, timeline.analysis) },
      ),
    ),
  };
}

export function latencyTimelineOption(
  inputs: ChartInputs,
  test: TestModel,
  groupName: string,
  direction: DirectionName,
  axis: TimeAxis,
): ChartOption {
  const timelines = timelinesOf(inputs, test, groupName, direction);
  const latencies = timelines.map(({ timeline }) => timeline.latency[inputs.percentileIndex] ?? []);
  const series = timelines.map(({ run, timeline }, position) =>
    lineSeries(
      inputs,
      run,
      timeline.t.map((time, index) => [time, latencies[position]?.[index] ?? null]),
    ),
  );
  return {
    ...timeOption(inputs, axis),
    yAxis: latencyAxis(inputs, latencies.flat()),
    tooltip: axisTooltip(
      inputs,
      (first) => axis.format(coordinate(first, 0)),
      (params) => format.latency(coordinate(params, 1)),
    ),
    series,
  };
}

/** One series of device samples, such as utilisation or temperature. */
export interface MonitorMeasure {
  readonly pick: (monitor: MonitorModel) => readonly Float[];
  readonly text: (value: number | undefined) => string;
  readonly min?: number;
  readonly max?: number;
  readonly scale?: boolean;
}

export const utilisation: MonitorMeasure = {
  pick: (monitor) => monitor.util,
  text: (value) => (value === undefined ? format.missing : `${format.trim(value, 1)}%`),
  min: 0,
  max: 100,
};

export const temperature: MonitorMeasure = {
  pick: (monitor) => monitor.temperature,
  text: (value) => (value === undefined ? format.missing : `${format.trim(value, 1)} °C`),
  scale: true,
};

export const hasMonitor = (test: TestModel): boolean =>
  test.results.some((result) => (result?.monitor?.t.length ?? 0) > 1);

export const hasTemperature = (test: TestModel): boolean =>
  test.results.some((result) => result?.monitor?.temperature.some(format.isNumber) ?? false);

export function monitorOption(
  inputs: ChartInputs,
  test: TestModel,
  measure: MonitorMeasure,
  axis: TimeAxis,
): ChartOption {
  return {
    ...timeOption(inputs, axis),
    yAxis: valueAxis(inputs, { formatter: measure.text, min: measure.min, max: measure.max, scale: measure.scale }),
    tooltip: axisTooltip(
      inputs,
      (first) => axis.format(coordinate(first, 0)),
      (params) => measure.text(coordinate(params, 1)),
    ),
    series: inputs.visibleRuns.flatMap((run) => {
      const monitor = resultOf(test, run)?.monitor;
      if (!monitor) {
        return [];
      }
      const values = measure.pick(monitor);
      return [
        lineSeries(
          inputs,
          run,
          monitor.t.map((time, index) => [time, values[index] ?? null]),
        ),
      ];
    }),
  };
}
