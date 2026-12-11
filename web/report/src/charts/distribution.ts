// Latency distributions on a "nines" axis, with the selected percentile
// marked, and the headline of each group of a multi-group test.
import * as format from '../format';
import {
  type DirectionName,
  directionOf,
  groupOf,
  type MetricKind,
  metricText,
  ninesOf,
  percentileOfNines,
  resultOf,
} from '../model/access';
import type { EntryModel } from '../model/compare';
import type { TestModel } from '../model/view';
import type { BarSeriesOption, ChartOption } from './echarts';
import {
  axisTooltip,
  baseOption,
  type ChartInputs,
  categoryAxis,
  coordinate,
  endLabel,
  itemTooltip,
  latencyAxis,
  lineSeries,
  namedAxisGrid,
  runColour,
  runLabel,
  runSeriesId,
  valueAxis,
  verticalMarker,
  withEndLabelRoom,
} from './parts';

export function distributionOption(
  inputs: ChartInputs,
  test: TestModel,
  groupName: string,
  direction: DirectionName,
): ChartOption {
  const curves = inputs.visibleRuns.map(
    (run) => directionOf(groupOf(resultOf(test, run), groupName), direction)?.latency.curve ?? [],
  );
  const series = inputs.visibleRuns.map((run, position) =>
    lineSeries(
      inputs,
      run,
      (curves[position] ?? []).map(([percentile, latency]) => [ninesOf(percentile), latency]),
      { showSymbol: false, ...endLabel(inputs, run) },
    ),
  );
  const [first] = series;
  if (first) {
    Object.assign(first, {
      markLine: verticalMarker(inputs, ninesOf(inputs.percentile), format.percentile(inputs.percentile)),
    });
  }

  return {
    ...baseOption(inputs),
    grid: withEndLabelRoom(inputs, { ...namedAxisGrid, top: 20 }),
    xAxis: valueAxis(inputs, {
      log: true,
      min: 1,
      // End at the decade that holds the last point, not at p99.9999.
      max: (extent) => 10 ** Math.max(1, Math.ceil(Math.log10(extent.max))),
      formatter: (value) => format.percentile(percentileOfNines(value)),
      name: 'Percentile',
    }),
    yAxis: latencyAxis(
      inputs,
      curves.flat().map(([, latency]) => latency),
    ),
    tooltip: axisTooltip(
      inputs,
      (first) => format.percentile(percentileOfNines(coordinate(first, 0) ?? 1)),
      (params) => format.latency(coordinate(params, 1)),
    ),
    series,
  };
}

/** Bars of the headline metric of each group, when a test has several. */
export function groupHeadlineOption(
  inputs: ChartInputs,
  entries: readonly EntryModel[],
  kind: MetricKind,
): ChartOption {
  const labelBars = inputs.visibleRuns.length <= 2;
  const text = (value: number | undefined) => metricText(kind, value);
  return {
    ...baseOption(inputs),
    grid: { left: 8, right: labelBars ? 72 : 24, top: 8, bottom: 8 },
    xAxis: valueAxis(inputs, { formatter: text, min: 0 }),
    yAxis: categoryAxis(inputs, { data: entries.map((entry) => entry.group), inverse: true }),
    tooltip: itemTooltip(inputs, (params) => ({ title: params.name, value: text(coordinate(params, 0)) })),
    series: inputs.visibleRuns.map(
      (run) =>
        ({
          id: runSeriesId(run),
          name: runLabel(inputs, run),
          type: 'bar',
          data: entries.map((entry) => entry.values[run]?.value ?? null),
          barMaxWidth: 24,
          barGap: '10%',
          itemStyle: { color: runColour(inputs, run), borderRadius: [0, 4, 4, 0] },
          emphasis: { focus: 'series', blurScope: 'coordinateSystem' },
          blur: { itemStyle: { opacity: 0.2 } },
          label: labelBars
            ? {
                show: true,
                position: 'right',
                color: inputs.chrome.ink2,
                formatter: (params) => text(coordinate(params, 0)),
              }
            : { show: false },
        }) satisfies BarSeriesOption,
    ),
  };
}
