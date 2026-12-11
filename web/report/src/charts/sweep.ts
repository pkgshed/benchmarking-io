// Charts of a scaling sweep: throughput and latency against the swept
// option, and latency against throughput.
import * as format from '../format';
import {
  type DirectionName,
  directionOf,
  groupOf,
  groupThroughput,
  latencyAt,
  type Measure,
  resultOf,
  type Sweep,
  sweepAxisName,
} from '../model/access';
import type { TestModel } from '../model/generated';
import type { ChartOption } from './echarts';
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
  runOfSeriesId,
  valueAxis,
  withEndLabelRoom,
} from './parts';

export interface SweepContext {
  readonly test: TestModel;
  readonly sweep: Sweep;
  /** One label per sweep point, aligned with test.groups. */
  readonly labels: readonly string[];
  readonly measure: Measure;
}

export function sweepThroughputOption(inputs: ChartInputs, context: SweepContext): ChartOption {
  const axisName = sweepAxisName[context.sweep];
  return {
    ...baseOption(inputs),
    grid: withEndLabelRoom(inputs, namedAxisGrid),
    xAxis: categoryAxis(inputs, { data: context.labels, name: axisName }),
    yAxis: valueAxis(inputs, { formatter: context.measure.axis, min: 0 }),
    tooltip: axisTooltip(
      inputs,
      (first) => `${axisName} ${first.name}`,
      (params) => context.measure.text(coordinate(params, 0)),
    ),
    series: inputs.visibleRuns.map((run) =>
      lineSeries(
        inputs,
        run,
        context.test.groups.map((name) => groupThroughput(groupOf(resultOf(context.test, run), name), context.measure)),
        endLabel(inputs, run),
      ),
    ),
  };
}

export function sweepLatencyOption(inputs: ChartInputs, context: SweepContext, direction: DirectionName): ChartOption {
  const axisName = sweepAxisName[context.sweep];
  const values = inputs.visibleRuns.map((run) =>
    context.test.groups.map(
      (name) =>
        latencyAt(directionOf(groupOf(resultOf(context.test, run), name), direction), inputs.percentileIndex) ?? null,
    ),
  );
  return {
    ...baseOption(inputs),
    grid: withEndLabelRoom(inputs, namedAxisGrid),
    xAxis: categoryAxis(inputs, { data: context.labels, name: axisName }),
    yAxis: latencyAxis(inputs, values.flat()),
    tooltip: axisTooltip(
      inputs,
      (first) => `${axisName} ${first.name} · ${direction} ${format.percentile(inputs.percentile)}`,
      (params) => format.latency(coordinate(params, 0)),
    ),
    series: inputs.visibleRuns.map((run, position) =>
      lineSeries(inputs, run, values[position] ?? [], endLabel(inputs, run)),
    ),
  };
}

/**
 * Latency against throughput shows where queueing starts to cost latency
 * without buying throughput: the knee of the curve.
 */
export function kneeOption(
  inputs: ChartInputs,
  context: SweepContext,
  direction: DirectionName,
  summed: boolean,
): ChartOption {
  const axisName = sweepAxisName[context.sweep];
  const curves = inputs.visibleRuns.map((run) =>
    context.test.groups.flatMap((name, index) => {
      const group = groupOf(resultOf(context.test, run), name);
      const throughput = groupThroughput(group, context.measure);
      const latency = latencyAt(directionOf(group, direction), inputs.percentileIndex);
      return throughput !== null && format.isNumber(latency)
        ? [{ point: [throughput, latency], label: context.labels[index] ?? name }]
        : [];
    }),
  );

  return {
    ...baseOption(inputs),
    grid: namedAxisGrid,
    xAxis: valueAxis(inputs, {
      formatter: context.measure.axis,
      name: summed
        ? `${format.sentence(context.measure.label)}, all directions`
        : format.sentence(context.measure.label),
      min: 0,
    }),
    yAxis: latencyAxis(
      inputs,
      curves.flat().map((entry) => entry.point[1]),
    ),
    tooltip: itemTooltip(inputs, (params) => {
      const run = runOfSeriesId(params.seriesId);
      const position = run === null ? -1 : inputs.visibleRuns.indexOf(run);
      const label = curves[position]?.[params.dataIndex]?.label ?? '';
      return {
        title: `${axisName} ${label}`,
        value: `${context.measure.text(coordinate(params, 0))} at ${format.latency(coordinate(params, 1))} ${format.percentile(inputs.percentile)}`,
      };
    }),
    series: inputs.visibleRuns.map((run, position) =>
      lineSeries(
        inputs,
        run,
        (curves[position] ?? []).map((entry) => entry.point),
        { showSymbol: true },
      ),
    ),
  };
}
