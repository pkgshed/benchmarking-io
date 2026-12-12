// Dot plots of every test's headline number, absolute and relative to
// the baseline. Log scales let tests of very different speed share an
// axis, and dots, unlike bars, imply no zero baseline.

import * as format from '../format';
import { type MetricKind, metricText, type RunIndex } from '../model/access';
import type { EntryModel } from '../model/compare';
import type { ChartOption, ScatterSeriesOption } from './echarts';
import {
  baseOption,
  type ChartInputs,
  categoryAxis,
  coordinate,
  dotSeries,
  itemTooltip,
  runColour,
  runOfSeriesId,
  valueAxis,
  verticalMarker,
} from './parts';

/** The y-axis labels of a headline chart; latency rows name their percentile. */
export const headlineLabels = (entries: readonly EntryModel[], kind: MetricKind): string[] =>
  entries.map((entry) => {
    const name = entry.group ? `${entry.title} · ${entry.group}` : entry.title;
    return kind === 'latency' ? `${name} (${entry.metric.split('.')[1]})` : name;
  });

export function headlineOption(inputs: ChartInputs, kind: MetricKind, entries: readonly EntryModel[]): ChartOption {
  const labels = headlineLabels(entries, kind);
  const labelValues = inputs.visibleRuns.length === 1;
  const text = (value: number | undefined) => metricText(kind, value);

  return {
    ...baseOption(inputs),
    grid: { left: 8, right: labelValues ? 72 : 24, top: 8, bottom: 8 },
    xAxis: valueAxis(inputs, { log: true, formatter: text }),
    yAxis: categoryAxis(inputs, { data: labels, inverse: true }),
    tooltip: itemTooltip(inputs, (params) => {
      const row = coordinate(params, 1) ?? 0;
      const run = runOfSeriesId(params.seriesId);
      const at = run === null ? undefined : entries[row]?.values[run]?.at;
      return { title: labels[row] ?? '', value: `${text(coordinate(params, 0))}${at ? ` at ${at}` : ''}` };
    }),
    series: inputs.visibleRuns.map((run) =>
      dotSeries(
        inputs,
        run,
        entries.flatMap((entry, row) => {
          const value = entry.values[run]?.value;
          return format.isNumber(value) && value > 0 ? [[value, row]] : [];
        }),
        labelValues
          ? {
              label: {
                show: true,
                position: 'right',
                color: inputs.chrome.ink2,
                formatter: (p) => text(coordinate(p, 0)),
              },
            }
          : {},
      ),
    ),
  };
}

/** Entries that the baseline and at least one other run both have. */
export const comparableEntries = (entries: readonly EntryModel[], baseline: RunIndex): EntryModel[] =>
  entries.filter((entry) => entry.ratios.some((ratio, run) => run !== baseline && format.isNumber(ratio)));

/** Whether the difference of a run in an entry is smaller than how much the runs varied from second to second. */
export type VariationCheck = (entry: EntryModel, run: RunIndex) => boolean;

/** A dot of the relative chart: a ratio and a row, plain or with a style of its own. */
type RelativeDot = [number, number] | { value: [number, number]; itemStyle: ScatterSeriesOption['itemStyle'] };

export function relativeOption(
  inputs: ChartInputs,
  entries: readonly EntryModel[],
  labels: readonly string[],
  baseline: RunIndex,
  withinVariation: VariationCheck = () => false,
): ChartOption {
  const baselineLabel = inputs.runs[baseline]?.label ?? '';
  // A hollow dot marks a difference smaller than how much the runs varied from second to second.
  const hollow = (run: RunIndex) => ({
    color: inputs.chrome.surface,
    borderColor: runColour(inputs, run),
    borderWidth: 2,
  });
  const series = inputs.visibleRuns
    .filter((run) => run !== baseline)
    .map((run) =>
      dotSeries(
        inputs,
        run,
        entries.flatMap((entry, row): RelativeDot[] => {
          const ratio = entry.ratios[run];
          if (!format.isNumber(ratio)) {
            return [];
          }
          return withinVariation(entry, run) ? [{ value: [ratio, row], itemStyle: hollow(run) }] : [[ratio, row]];
        }),
      ),
    );
  const [first] = series;
  if (first) {
    // The category axis runs top to bottom, so "start" is the top, clear
    // of the tick labels.
    Object.assign(first, { markLine: verticalMarker(inputs, 1, baselineLabel, 'start') });
  }

  return {
    ...baseOption(inputs),
    grid: { left: 8, right: 32, top: 28, bottom: 36 },
    xAxis: valueAxis(inputs, {
      log: true,
      logBase: 2,
      formatter: format.percent,
      name: `Relative to ${baselineLabel} (higher is better)`,
    }),
    yAxis: categoryAxis(inputs, { data: labels, inverse: true }),
    tooltip: itemTooltip(inputs, (params) => {
      const row = coordinate(params, 1) ?? 0;
      const run = runOfSeriesId(params.seriesId);
      const entry = entries[row];
      const varied = entry !== undefined && run !== null && withinVariation(entry, run);
      return {
        title: labels[row] ?? '',
        value: `${format.percent(coordinate(params, 0))} of baseline${varied ? ', within the variation of the runs' : ''}`,
        colour: run === null ? undefined : runColour(inputs, run),
      };
    }),
    series,
  };
}
