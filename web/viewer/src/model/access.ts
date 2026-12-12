// Typed access to the report data, and the measures charts and tables
// read from it. Everything here is pure, so it is tested without a DOM.
import * as format from '../format';
import { type EntryModel, unscoredCategory } from './compare';
import type { DirectionModel, Float, GroupModel, TestResultModel, TimelineModel } from './generated';
import type { Model, TestModel } from './view';

/** The position of a run in Model.runs. Colours and series follow it. */
export type RunIndex = number & { readonly __brand: 'RunIndex' };

export type MetricKind = TestModel['metricKind'];
export type DirectionName = DirectionModel['name'];
export type Sweep = Exclude<TestModel['sweep'], ''>;

export const runIndices = (model: Model): RunIndex[] => model.runs.map((_, index) => index as RunIndex);

export const resultOf = (test: TestModel, run: RunIndex): TestResultModel | null => test.results[run] ?? null;

export const groupOf = (result: TestResultModel | null, name: string): GroupModel | undefined =>
  result?.groups.find((group) => group.name === name);

export const directionOf = (group: GroupModel | undefined, name: DirectionName): DirectionModel | undefined =>
  group?.directions.find((direction) => direction.name === name);

export const latencyAt = (direction: DirectionModel | undefined, percentileIndex: number): Float | undefined =>
  direction?.latency.percentiles[percentileIndex];

const directionOrder: readonly DirectionName[] = ['read', 'write', 'trim', 'sync'];

/** The directions present in any run of a test, in a fixed order. */
export function directionsOf(test: TestModel, include: (direction: DirectionModel) => boolean = () => true) {
  const present = new Set<DirectionName>();
  for (const result of test.results) {
    for (const group of result?.groups ?? []) {
      for (const direction of group.directions) {
        if (include(direction)) {
          present.add(direction.name);
        }
      }
    }
  }
  return directionOrder.filter((name) => present.has(name));
}

export const sweepAxisName: Readonly<Record<Sweep, string>> = {
  iodepth: 'Queue depth per job',
  numjobs: 'Job count',
  bs: 'Block size',
};

/**
 * Labels the points of a sweep. Points align by group name across runs;
 * the label comes from the first run that has the group.
 */
export function sweepLabels(test: TestModel): string[] {
  return test.groups.map((name) => {
    for (const result of test.results) {
      const group = groupOf(result, name);
      if (group?.sweepValue) {
        return test.sweep === 'bs' ? format.blockSize(group.sweepValue) : group.sweepValue;
      }
    }
    return name;
  });
}

/** A way to read and print one throughput number. */
export interface Measure {
  readonly label: 'IOPS' | 'throughput';
  readonly of: (direction: DirectionModel) => Float;
  readonly series: (timeline: TimelineModel) => Float[];
  readonly text: (value: Float | undefined) => string;
  readonly axis: (value: Float | undefined) => string;
}

export const measures = {
  iops: {
    label: 'IOPS',
    of: (direction) => direction.iops,
    series: (timeline) => timeline.iops,
    text: format.iops,
    axis: format.count,
  },
  bandwidth: {
    label: 'throughput',
    of: (direction) => direction.bandwidth,
    series: (timeline) => timeline.bandwidth,
    text: format.bandwidth,
    axis: format.bandwidth,
  },
} as const satisfies Record<'iops' | 'bandwidth', Measure>;

/** Bandwidth tests are drawn in bytes per second, all others in IOPS. */
export const throughputMeasure = (test: TestModel): Measure =>
  test.metricKind === 'bandwidth' ? measures.bandwidth : measures.iops;

/** Sums a group's throughput over its directions; sync has none. */
export function groupThroughput(group: GroupModel | undefined, measure: Measure): number | null {
  const values = (group?.directions ?? [])
    .filter((direction) => direction.name !== 'sync')
    .map((direction) => measure.of(direction))
    .filter(format.isNumber);
  return values.length === 0 ? null : values.reduce((sum, value) => sum + value, 0);
}

export function metricText(kind: MetricKind, value: Float | undefined): string {
  switch (kind) {
    case 'bandwidth':
      return format.bandwidth(value);
    case 'latency':
      return format.latency(value);
    case 'iops':
      return format.iops(value);
  }
}

/** Reads "read.p99" as "Read p99 latency" and "total.iops" as "Total IOPS". */
export function metricName(metric: string): string {
  const [direction = '', measure = ''] = metric.split('.');
  const measureName = measure === 'iops' ? 'IOPS' : measure === 'bandwidth' ? 'throughput' : `${measure} latency`;
  return `${format.sentence(direction)} ${measureName}`;
}

/** Summarizes a group's workload, for example "randread · 4 KiB · QD32". */
export function paramsText(group: GroupModel | undefined): string {
  if (!group) {
    return '';
  }
  const params = group.params;
  const mix = params.rwmixread ? Number(params.rwmixread) : undefined;
  const parts = [
    params.rw && mix !== undefined && params.rw.includes('rw') ? `${params.rw} ${mix}/${100 - mix}` : params.rw,
    params.bs && format.blockSize(params.bs),
    params.iodepth && `QD${params.iodepth}`,
    params.numjobs && (params.numjobs === '1' ? '1 job' : `${params.numjobs} jobs`),
    params.ioengine,
    params.direct === undefined ? undefined : params.direct === '1' ? 'O_DIRECT' : 'buffered',
    params.sync,
  ];
  return parts.filter(Boolean).join(' · ');
}

export const entryLabel = (entry: EntryModel): string =>
  entry.group ? `${entry.title} · ${entry.group}` : entry.title;

/** Preparation jobs are shown, but not scored. */
export const scoredEntries = (model: Model): EntryModel[] =>
  model.comparison.entries.filter((entry) => entry.category !== unscoredCategory);

export function firstGroup(test: TestModel): GroupModel | undefined {
  return test.results.find((result) => result && result.groups.length > 0)?.groups[0];
}

/** The last sample time of any timeline or device sample of a test. */
export function timelineEnd(test: TestModel): number {
  const lastTimes = test.results.flatMap((result) => [
    ...(result?.groups ?? []).flatMap((group) => group.directions.map((direction) => direction.timeline?.t.at(-1))),
    result?.monitor?.t.at(-1),
  ]);
  return Math.ceil(Math.max(0, ...lastTimes.filter(format.isNumber)));
}

/**
 * Maps a percentile onto a "nines" axis, where p90, p99 and p99.9 are
 * evenly spaced, so the tail gets as much room as the median.
 */
export const ninesOf = (percentile: number): number => 1 / (1 - percentile / 100);
export const percentileOfNines = (nines: number): number => 100 * (1 - 1 / nines);
