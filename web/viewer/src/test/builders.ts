// Small run documents for the tests of the readings. A test states only
// the data it is about; everything else comes from the run of the Go
// test fixture.
import type {
  DirectionModel,
  GroupModel,
  HeadlineModel,
  LatencyModel,
  MonitorModel,
  RunModel,
  RunReport,
  TestReport,
  TimelineModel,
} from '../model/generated';
import { defaultPercentiles, type Model, mergeRuns } from '../model/view';
import { loadRunReport } from './fixture';

/** Latency with the given percentiles in nanoseconds, keyed by percentile; the others are missing. */
export function latency(percentiles: Readonly<Record<number, number>>, samples = 100_000): LatencyModel {
  const values = defaultPercentiles.map((percentile) => percentiles[percentile] ?? null);
  return {
    mean: percentiles[50] ?? null,
    min: null,
    max: null,
    stdDev: null,
    samples,
    percentiles: values,
    curve: [],
  };
}

/** A per-second timeline. latency holds one series, for p99; the other percentiles are missing. */
export function timeline(fields: {
  readonly iops?: readonly number[];
  readonly bandwidth?: readonly number[];
  readonly p99?: readonly number[];
}): TimelineModel {
  const length = Math.max(fields.iops?.length ?? 0, fields.bandwidth?.length ?? 0, fields.p99?.length ?? 0);
  const p99 = [...(fields.p99 ?? [])];
  return {
    t: Array.from({ length }, (_, second) => second + 1),
    iops: [...(fields.iops ?? [])],
    bandwidth: [...(fields.bandwidth ?? [])],
    latency: defaultPercentiles.map((percentile) => (percentile === 99 ? p99 : [])),
    analysis: null,
  };
}

export const direction = (name: DirectionModel['name'], fields: Partial<DirectionModel> = {}): DirectionModel => ({
  name,
  iops: null,
  bandwidth: null,
  ios: 0,
  latency: latency({}),
  timeline: null,
  ...fields,
});

export const group = (
  name: string,
  directions: readonly DirectionModel[],
  fields: Partial<GroupModel> = {},
): GroupModel => ({
  name,
  sweepValue: '',
  offsetS: 0,
  params: {},
  userCpu: null,
  systemCpu: null,
  directions: [...directions],
  ...fields,
});

/** A completed test. Its metric, such as "read.p99", sets the kind and direction of the headline. */
export function test(
  id: string,
  metric: string,
  groups: readonly GroupModel[],
  fields: Partial<Omit<TestReport, 'result'>> = {},
): TestReport {
  const [metricDirection = 'read', measure = 'iops'] = metric.split('.');
  const metricKind = measure === 'iops' || measure === 'bandwidth' ? measure : 'latency';
  return {
    id,
    title: id,
    category: id.split('/')[0] ?? '',
    description: '',
    metric,
    metricKind,
    metricDirection: metricDirection as TestReport['metricDirection'],
    metricPercentile: metricKind === 'latency' ? Number(measure.slice(1)) : 0,
    sweep: '',
    reference: '',
    ...fields,
    result: { status: 'completed', reason: '', groups: [...groups], monitor: null },
  };
}

/** A test with device samples: one per second, with the given temperatures in °C. */
export function withTemperatures(report: TestReport, temperatures: readonly number[]): TestReport {
  const seconds = temperatures.map((_, second) => second + 1);
  const missing = () => temperatures.map(() => null);
  const monitor: MonitorModel = {
    t: seconds,
    util: missing(),
    queueSize: missing(),
    readIops: missing(),
    writeIops: missing(),
    readBandwidth: missing(),
    writeBandwidth: missing(),
    readAwaitMs: missing(),
    writeAwaitMs: missing(),
    temperature: [...temperatures],
  };
  return { ...report, result: { ...report.result, monitor } };
}

export const headline = (testId: string, metricKind: HeadlineModel['metricKind'], value: number): HeadlineModel => ({
  testId,
  title: testId,
  category: testId.split('/')[0] ?? '',
  group: '',
  metric: '',
  metricKind,
  value,
  at: '',
});

/** A run document with the given tests, on top of the run of the fixture. */
export function runReport(
  tests: readonly TestReport[],
  fields: { readonly run?: Partial<RunModel>; readonly headlines?: readonly HeadlineModel[] } = {},
): RunReport {
  const base = loadRunReport();
  return {
    ...base,
    percentiles: [...defaultPercentiles],
    run: { ...base.run, ...fields.run },
    tests: [...tests],
    headlines: [...(fields.headlines ?? [])],
  };
}

/** The page model of the given runs, compared with the first. */
export const modelOf = (...reports: readonly RunReport[]): Model =>
  mergeRuns(
    reports.map((report, index) => ({ key: `run-${index}`, slot: index, source: 'test', report })),
    { baselineKey: 'run-0', nameBy: null },
  );
