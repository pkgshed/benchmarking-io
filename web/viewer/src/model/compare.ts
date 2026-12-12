// Compares runs by their headline numbers. Each run document carries its
// own headlines; this ranks them against a baseline run.
//
// Ratios are oriented so that above 1 is better: throughput ratios are
// run over baseline, latency ratios baseline over run. Scores are their
// geometric means, which keeps one extreme test from dominating, as in
// SPEC benchmarks. Preparation jobs set up rather than measure, so they
// are shown but not scored.
import type { Float, HeadlineModel } from './generated';

export interface ValueModel {
  readonly value: Float;
  /** The sweep value at which a sweep reached its best result. */
  readonly at: string;
}

/** One headline with the value of every run, and ratios to the baseline. */
export interface EntryModel {
  readonly testId: string;
  readonly title: string;
  readonly category: string;
  readonly group: string;
  readonly metric: string;
  readonly metricKind: HeadlineModel['metricKind'];
  readonly values: readonly (ValueModel | null)[];
  readonly ratios: readonly (number | null)[];
}

export interface CategoryScoreModel {
  readonly category: string;
  readonly title: string;
  readonly score: number | null;
  readonly entries: number;
}

export interface ScoreModel {
  readonly overall: number | null;
  readonly entries: number;
  readonly categories: readonly CategoryScoreModel[];
}

export interface ComparisonModel {
  readonly baseline: number;
  readonly entries: readonly EntryModel[];
  readonly scores: readonly ScoreModel[];
}

/** What the comparison needs to know about categories. */
export interface CategoryOrder {
  readonly rankOf: (category: string) => number;
  readonly titleOf: (category: string) => string;
}

/** The category of preparation jobs, which set the target up rather than measure it. */
export const unscoredCategory = 'prepare';

const entryKey = (headline: HeadlineModel): string => `${headline.testId}#${headline.group}`;

/** Gathers the headlines of all runs, by category and then by first appearance. */
function collectEntries(headlines: readonly (readonly HeadlineModel[])[], order: CategoryOrder) {
  const entries: { headline: HeadlineModel; values: (ValueModel | null)[] }[] = [];
  const positions = new Map<string, number>();
  headlines.forEach((runHeadlines, run) => {
    for (const headline of runHeadlines) {
      const key = entryKey(headline);
      let position = positions.get(key);
      if (position === undefined) {
        position = entries.length;
        positions.set(key, position);
        entries.push({ headline, values: headlines.map(() => null) });
      }
      const entry = entries[position];
      if (entry) {
        entry.values[run] = { value: headline.value, at: headline.at };
      }
    }
  });
  // Array.prototype.sort is stable, so first appearance orders ties.
  return entries.sort((a, b) => order.rankOf(a.headline.category) - order.rankOf(b.headline.category));
}

function ratiosOf(values: readonly (ValueModel | null)[], kind: HeadlineModel['metricKind'], baseline: number) {
  const reference = values[baseline]?.value;
  return values.map((value) => {
    const current = value?.value;
    if (typeof reference !== 'number' || reference <= 0 || typeof current !== 'number' || current <= 0) {
      return null;
    }
    return kind === 'latency' ? reference / current : current / reference;
  });
}

const geometricMean = (values: readonly number[]): number | null =>
  values.length === 0 ? null : Math.exp(values.reduce((sum, value) => sum + Math.log(value), 0) / values.length);

function scoreOf(entries: readonly EntryModel[], run: number, order: CategoryOrder): ScoreModel {
  const byCategory = new Map<string, number[]>();
  const overall: number[] = [];
  for (const entry of entries) {
    const ratio = entry.ratios[run];
    if (ratio === null || ratio === undefined || entry.category === unscoredCategory) {
      continue;
    }
    overall.push(ratio);
    byCategory.set(entry.category, [...(byCategory.get(entry.category) ?? []), ratio]);
  }
  return {
    overall: geometricMean(overall),
    entries: overall.length,
    categories: [...byCategory].map(([category, ratios]) => ({
      category,
      title: order.titleOf(category),
      score: geometricMean(ratios),
      entries: ratios.length,
    })),
  };
}

/** Compares runs, given as the headlines of each, against runs[baseline]. */
export function compareRuns(
  headlines: readonly (readonly HeadlineModel[])[],
  baseline: number,
  order: CategoryOrder,
): ComparisonModel {
  const entries: EntryModel[] = collectEntries(headlines, order).map(({ headline, values }) => ({
    testId: headline.testId,
    title: headline.title,
    category: headline.category,
    group: headline.group,
    metric: headline.metric,
    metricKind: headline.metricKind,
    values,
    ratios: ratiosOf(values, headline.metricKind, baseline),
  }));
  return {
    baseline,
    entries,
    scores: headlines.map((_, run) => scoreOf(entries, run, order)),
  };
}
