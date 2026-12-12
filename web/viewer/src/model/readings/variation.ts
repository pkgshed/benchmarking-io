// How much a run varied from second to second, against the difference
// between two runs. Each run is measured once, so the page cannot tell
// how much a repeat would vary; a difference smaller than the variation
// within the runs is one to treat with care rather than noise.
import * as format from '../../format';
import { groupOf, type RunIndex, scoredEntries } from '../access';
import type { EntryModel } from '../compare';
import type { Model } from '../view';
import { change, type Reading } from './reading';

/**
 * How much a run varied from second to second in the steady phase of the
 * test of a throughput headline: half the band from its slowest to its
 * fastest 1 % of seconds, as a share of its median. Null for latency
 * headlines and for timelines too short to analyse.
 */
export function variationOf(model: Model, entry: EntryModel, run: RunIndex): number | null {
  if (entry.metricKind === 'latency') {
    return null;
  }
  const test = model.tests.find((candidate) => candidate.id === entry.testId);
  const result = test?.results[run] ?? null;
  const group = entry.group ? groupOf(result, entry.group) : result?.groups[0];
  const analysed = (group?.directions ?? [])
    .map((direction) => direction.timeline?.analysis)
    .find((analysis) => analysis?.measure === entry.metricKind);
  if (!analysed) {
    return null;
  }
  const { steadyP1, steadyP99, steadyMedian } = analysed;
  if (
    !format.isNumber(steadyP1) ||
    !format.isNumber(steadyP99) ||
    !format.isNumber(steadyMedian) ||
    steadyMedian <= 0
  ) {
    return null;
  }
  return (steadyP99 - steadyP1) / (2 * steadyMedian);
}

/** The larger variation of a run and the baseline, when their difference is smaller than it; otherwise null. */
export function withinVariation(model: Model, entry: EntryModel, run: RunIndex): number | null {
  const ratio = entry.ratios[run];
  const own = variationOf(model, entry, run);
  const baseline = variationOf(model, entry, model.comparison.baseline as RunIndex);
  if (!format.isNumber(ratio) || own === null || baseline === null) {
    return null;
  }
  const variation = Math.max(own, baseline);
  return Math.abs(ratio - 1) < variation ? variation : null;
}

/** Differences from the baseline that are smaller than how much the runs varied from second to second. */
export function variationReadings(model: Model): Reading[] {
  const baseline = model.comparison.baseline as RunIndex;
  const baselineLabel = model.runs[baseline]?.label ?? 'the baseline';
  return scoredEntries(model).flatMap((entry) =>
    model.runs.flatMap((_, index): Reading[] => {
      const run = index as RunIndex;
      const ratio = entry.ratios[run];
      const variation = run === baseline ? null : withinVariation(model, entry, run);
      if (variation === null || !format.isNumber(ratio)) {
        return [];
      }
      return [
        {
          kind: 'variation',
          severity: 'info',
          testId: entry.testId,
          run,
          scope: entry.group,
          fact: `The difference from ${baselineLabel}, ${change(ratio)}, is smaller than how much the runs varied from second to second, ±${format.percent(variation)}.`,
          meaning: "A single run of each can't show whether the difference would repeat, so treat it with care.",
          weight: 0,
        },
      ];
    }),
  );
}
