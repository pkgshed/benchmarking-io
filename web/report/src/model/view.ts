// The model the page renders: any number of run documents merged into
// one, with tests aligned by ID and every run compared with a baseline.
import { type ComparisonModel, compareRuns } from './compare';
import type { CategoryModel, RunModel, RunReport, TestReport, TestResultModel } from './generated';

/** A run document the page has loaded. */
export interface LoadedRun {
  /** Identifies the run while it stays loaded. */
  readonly key: string;
  /** The colour slot, kept while the run stays loaded, so colours follow runs. */
  readonly slot: number;
  /** Where the run came from: the page itself, or an archive's file name. */
  readonly source: string;
  readonly report: RunReport;
}

export interface ViewRun extends RunModel {
  /** What the page calls the run in legends, chips and tables. */
  readonly label: string;
  readonly key: string;
  readonly slot: number;
  readonly source: string;
}

/** A test across all runs. */
export interface TestModel extends Omit<TestReport, 'result'> {
  /** The union of the group names of all runs, in order. */
  readonly groups: readonly string[];
  /** One element per run, null where a run lacks the test. */
  readonly results: readonly (TestResultModel | null)[];
}

export interface Model {
  readonly title: string;
  readonly tools: readonly string[];
  readonly percentiles: readonly number[];
  readonly runs: readonly ViewRun[];
  readonly categories: readonly CategoryModel[];
  readonly tests: readonly TestModel[];
  readonly comparison: ComparisonModel;
}

/** The percentiles diskbench tracks, for a page without runs. */
export const defaultPercentiles: readonly number[] = [50, 90, 95, 99, 99.9, 99.99];

export function titleOf(runs: readonly RunModel[]): string {
  if (runs.length === 0) {
    return 'Disk benchmark viewer';
  }
  return runs.length === 1 ? `Disk benchmark: ${runs[0]?.name}` : 'Disk benchmark comparison';
}

function mergeTests(reports: readonly RunReport[]): TestModel[] {
  const tests: { test: TestReport; groups: string[]; results: (TestResultModel | null)[] }[] = [];
  const positions = new Map<string, number>();
  reports.forEach((report, run) => {
    for (const test of report.tests) {
      let position = positions.get(test.id);
      if (position === undefined) {
        position = tests.length;
        positions.set(test.id, position);
        tests.push({ test, groups: [], results: reports.map(() => null) });
      }
      const merged = tests[position];
      if (!merged) {
        continue;
      }
      // A failed job may lack its description; take the first run's that has one.
      if (!merged.test.title && test.title) {
        merged.test = test;
      }
      for (const group of test.result.groups) {
        if (!merged.groups.includes(group.name)) {
          merged.groups.push(group.name);
        }
      }
      merged.results[run] = test.result;
    }
  });
  return tests.map(({ test, groups, results }) => {
    const { result: _result, ...description } = test;
    return { ...description, groups, results };
  });
}

function mergeCategories(reports: readonly RunReport[]): CategoryModel[] {
  const categories = new Map<string, CategoryModel>();
  for (const report of reports) {
    for (const category of report.categories) {
      const known = categories.get(category.id);
      const tests = known
        ? [...known.tests, ...category.tests.filter((id) => !known.tests.includes(id))]
        : category.tests;
      categories.set(category.id, { ...(known ?? category), tests });
    }
  }
  // Array.prototype.sort is stable, so first appearance orders ties.
  return [...categories.values()].sort((a, b) => a.rank - b.rank);
}

/**
 * Merges loaded runs into the page model and compares them with the run
 * whose key is baselineKey, or the first run when that key is unknown.
 */
export function mergeRuns(loaded: readonly LoadedRun[], baselineKey: string | null): Model {
  const reports = loaded.map((run) => run.report);
  const categories = mergeCategories(reports);
  const baseline = Math.max(
    0,
    loaded.findIndex((run) => run.key === baselineKey),
  );
  const runs = loaded.map((run) => ({
    ...run.report.run,
    label: run.report.run.name,
    key: run.key,
    slot: run.slot,
    source: run.source,
  }));
  return {
    title: titleOf(runs),
    tools: [...new Set(reports.map((report) => report.tool))],
    percentiles: reports[0]?.percentiles ?? defaultPercentiles,
    runs,
    categories,
    tests: mergeTests(reports),
    comparison: compareRuns(
      reports.map((report) => report.headlines),
      baseline,
      {
        rankOf: (id) => categories.find((category) => category.id === id)?.rank ?? Number.MAX_SAFE_INTEGER,
        titleOf: (id) => categories.find((category) => category.id === id)?.title ?? id,
      },
    ),
  };
}
