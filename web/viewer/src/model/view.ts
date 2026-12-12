// The model the page renders: any number of run documents merged into
// one, with tests aligned by ID and every run compared with a baseline.
import type { RunIndex } from './access';
import { attributeId, attributesOf, differencesAmong, nameInText, namesBy } from './attributes';
import { type ComparisonModel, compareRuns } from './compare';
import type { CategoryModel, RunModel, RunReport, TestReport, TestResultModel } from './generated';

/** A run document the page has loaded. */
export interface LoadedRun {
  /** Identifies the run while it stays loaded. */
  readonly key: string;
  /** The colour slot, kept while the run stays loaded, so colours follow runs. */
  readonly slot: number;
  /** Where the run came from: the file name of its archive, or the test fixture. */
  readonly source: string;
  readonly report: RunReport;
}

export interface ViewRun extends RunModel {
  /**
   * What the page calls the run in legends, chips and tables: its name,
   * or its value of the attribute that the page names runs by.
   */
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

/** An attribute that the page can name its runs by. */
export interface NameOption {
  readonly id: string;
  readonly title: string;
}

/** What the reader of the page chose about how runs are compared and named. */
export interface ViewChoices {
  /** The key of the run that the others are compared with; the first run when unknown. */
  readonly baselineKey: string | null;
  /** The id of the attribute that names the runs; their names when null or unknown. */
  readonly nameBy: string | null;
}

export interface Model {
  readonly title: string;
  readonly tools: readonly string[];
  readonly percentiles: readonly number[];
  readonly runs: readonly ViewRun[];
  /** The attributes in which the runs differ. Only these tell runs apart, so only these can name them. */
  readonly nameOptions: readonly NameOption[];
  /** The id of the attribute that names the runs, or null when their names do. */
  readonly nameBy: string | null;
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
 * Merges loaded runs into the page model, compares them with the chosen
 * baseline, and names them by the chosen attribute. A choice that no
 * longer fits the runs, such as an attribute in which they no longer
 * differ, falls back to its default.
 */
export function mergeRuns(loaded: readonly LoadedRun[], choices: ViewChoices): Model {
  const reports = loaded.map((run) => run.report);
  const categories = mergeCategories(reports);
  const baseline = Math.max(
    0,
    loaded.findIndex((run) => run.key === choices.baselineKey),
  );

  const attributes = attributesOf(reports.map((report) => report.run));
  const everyRun = loaded.map((_, run) => run as RunIndex);
  const differences = differencesAmong(attributes, everyRun);
  const namedBy = differences.find((attribute) => attributeId(attribute) === choices.nameBy);
  const names = reports.map((report) => report.run.name);
  const labels = namedBy ? namesBy(namedBy, names) : names;

  const runs = loaded.map((run, position) => ({
    ...run.report.run,
    label: labels[position] ?? run.report.run.name,
    key: run.key,
    slot: run.slot,
    source: run.source,
  }));
  return {
    title: titleOf(runs),
    tools: [...new Set(reports.map((report) => report.tool))],
    percentiles: reports[0]?.percentiles ?? defaultPercentiles,
    runs,
    nameOptions: differences.map((attribute) => ({ id: attributeId(attribute), title: nameInText(attribute) })),
    nameBy: namedBy ? attributeId(namedBy) : null,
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
