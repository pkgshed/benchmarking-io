// The report data of the Go test fixture, which the Go tests keep as a
// golden file. Both sides of the report work from the same data.
import { readFileSync } from 'node:fs';
import type { ChartInputs } from '../charts/parts';
import { type RunIndex, runIndices } from '../model/access';
import { checkRunReport } from '../model/data';
import type { RunReport } from '../model/generated';
import { type LoadedRun, type Model, mergeRuns, type TestModel } from '../model/view';
import type { Chrome } from '../theme';

const fixtureUrl = new URL('../../../../internal/report/testdata/run-report.json.golden', import.meta.url);

/** The run document of the Go test fixture. */
export const loadRunReport = (): RunReport => checkRunReport(JSON.parse(readFileSync(fixtureUrl, 'utf8')));

/** Two runs to compare: the fixture, and a relabelled copy of it. */
export function twoRuns(): LoadedRun[] {
  const report = loadRunReport();
  const copy = { ...report, run: { ...report.run, name: `${report.run.name} copy` } };
  return [
    { key: 'run-0', slot: 0, source: 'page', report },
    { key: 'run-1', slot: 1, source: 'copy.diskbench.zip', report: copy },
  ];
}

/** The page model of the two runs, compared with the first. */
export const loadFixture = (): Model => mergeRuns(twoRuns(), { baselineKey: 'run-0', nameBy: null });

export function findTest(model: Model, id: string): TestModel {
  const test = model.tests.find((candidate) => candidate.id === id);
  if (!test) {
    throw new Error(`fixture lacks test ${id}`);
  }
  return test;
}

export const testChrome: Chrome = {
  surface: '#ffffff',
  ink1: '#191919',
  ink2: '#666666',
  grid: '#e7e7e7',
  axis: '#c2c2c2',
  font: 'system-ui',
  series: ['#257de0', '#f47230', '#00b894', '#f2a600', '#ee7fac', '#008a17', '#6a4ce2', '#ec4647'],
};

export function inputsFor(model: Model, visibleRuns: readonly RunIndex[] = runIndices(model)): ChartInputs {
  const percentileIndex = model.percentiles.indexOf(99);
  return {
    chrome: testChrome,
    runs: model.runs,
    visibleRuns,
    percentileIndex,
    percentile: model.percentiles[percentileIndex] ?? 99,
  };
}
