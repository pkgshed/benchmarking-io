// Readings turn the numbers of a run into findings in plain words: what
// happened, with the numbers it rests on, and what it likely means. Each
// kind of reading is a pure function of the page model, so the readings
// are tested without a DOM. A reading stays silent when the data does
// not support it: no reading is better than a wrong one.
import * as format from '../../format';
import { type RunIndex, runIndices } from '../access';
import { unscoredCategory } from '../compare';
import type { DirectionModel, GroupModel } from '../generated';
import type { Model, TestModel } from '../view';

/**
 * How much a reading matters. A warning questions what a result
 * measures, a notable reading shows a clear effect, and an info reading
 * describes what is ordinary.
 */
export type Severity = 'warning' | 'notable' | 'info';

export interface Reading {
  readonly kind: string;
  readonly severity: Severity;
  /** The test the reading is about, or null for a whole run or the comparison. */
  readonly testId: string | null;
  /** The run the reading is about, or null for several runs. */
  readonly run: RunIndex | null;
  /** The group and direction within the test, such as "randread-4k · write"; empty for a whole test. */
  readonly scope: string;
  /** What happened, with the numbers it rests on. */
  readonly fact: string;
  /** What it likely means; empty when the facts speak for themselves. */
  readonly meaning: string;
  /**
   * The strength of the effect, from 0 for none to 1, so readings of
   * different kinds compare. An effect by a factor maps through strengthOf.
   */
  readonly weight: number;
}

/** Maps an effect by a factor, such as 10× the median, onto 0 to 1: 2× gives 0.5, 10× gives 0.9. */
export const strengthOf = (factor: number): number => (factor > 1 ? 1 - 1 / factor : 0);

const severityRank: Readonly<Record<Severity, number>> = { warning: 0, notable: 1, info: 2 };

/** Orders readings by severity, then by the size of their effect. */
export const byImportance = (a: Reading, b: Reading): number =>
  severityRank[a.severity] - severityRank[b.severity] || b.weight - a.weight;

/** The value at a percentile of values, by the nearest-rank method; null without values. */
export function percentileOf(values: readonly number[], percent: number): number | null {
  if (values.length === 0) {
    return null;
  }
  const sorted = [...values].sort((a, b) => a - b);
  const rank = Math.ceil((percent / 100) * sorted.length);
  return sorted[Math.min(Math.max(rank, 1), sorted.length) - 1] ?? null;
}

export const medianOf = (values: readonly number[]): number | null => percentileOf(values, 50);

/** Names what a direction does, for sentences such as "Half the reads finished". */
export const ioNoun: Readonly<Record<DirectionModel['name'], string>> = {
  read: 'reads',
  write: 'writes',
  trim: 'trims',
  sync: 'flushes',
};

/** The group and direction a reading is about. The group only counts in tests with several. */
export const scopeOf = (test: TestModel, group: GroupModel, direction?: DirectionModel['name']): string =>
  [test.groups.length > 1 ? group.name : '', direction ?? ''].filter(Boolean).join(' · ');

/** A ratio as a multiple, such as "2.4×", for ratios of 1 and more. */
export const times = (ratio: number): string => `${format.trim(ratio, ratio >= 10 ? 0 : 1)}×`;

/** A ratio as a signed change, such as "+26%" or "−6%". */
export const change = (ratio: number): string =>
  `${ratio >= 1 ? '+' : '−'}${format.trim(Math.abs(ratio - 1) * 100, Math.abs(ratio - 1) >= 0.1 ? 0 : 1)}%`;

/** A group of one run of a test. */
export interface GroupSite {
  readonly test: TestModel;
  readonly run: RunIndex;
  readonly group: GroupModel;
}

/** A direction within a group of one run of a test. */
export interface DirectionSite extends GroupSite {
  readonly direction: DirectionModel;
}

/**
 * Every group of every run of every test, in page order. Preparation jobs
 * set the target up rather than measure it, so they have no readings.
 */
export const groupSites = (model: Model): GroupSite[] =>
  model.tests
    .filter((test) => test.category !== unscoredCategory)
    .flatMap((test) =>
      runIndices(model).flatMap((run) => (test.results[run]?.groups ?? []).map((group) => ({ test, run, group }))),
    );

/** Every direction of every group, in page order. */
export const directionSites = (model: Model): DirectionSite[] =>
  groupSites(model).flatMap((site) => site.group.directions.map((direction) => ({ ...site, direction })));

/** The index of a percentile in the percentiles of the report, or null when the report lacks it. */
export function percentileIndex(percentiles: readonly number[], percentile: number): number | null {
  const index = percentiles.indexOf(percentile);
  return index === -1 ? null : index;
}
