// The reading of a comparison: how each run fares against the baseline
// across all scored tests.
import { entryLabel, type RunIndex, runIndices, scoredEntries } from '../access';
import type { EntryModel } from '../compare';
import type { Model } from '../view';
import { change, medianOf, type Reading } from './reading';
import { withinVariation } from './variation';

// Ratios within this band around 1 count as about equal. A run that does
// better or worse in this share of the tests does so clearly.
const equalBand = 0.03;
const clearShare = 0.75;

/** Joins clauses as "a, b and c". */
const listed = (clauses: readonly string[]): string =>
  clauses.length > 1 ? `${clauses.slice(0, -1).join(', ')} and ${clauses.at(-1)}` : (clauses[0] ?? '');

/** Counts how the tests turned out, leaving out the outcomes that no test had. */
const countsText = (baseline: string, tests: number, better: number, worse: number, equal: number): string =>
  listed([
    `better than ${baseline} in ${better} of ${tests} tests`,
    ...(worse > 0 ? [`worse in ${worse}`] : []),
    ...(equal > 0 ? [`within ${equalBand * 100}% in ${equal}`] : []),
  ]);

interface Ratio {
  readonly entry: EntryModel;
  readonly ratio: number;
}

/** How each run fares against the baseline: in how many tests it does better, and where most. */
export function comparisonReadings(model: Model): Reading[] {
  const baseline = model.comparison.baseline;
  const baselineLabel = model.runs[baseline]?.label ?? 'the baseline';
  const entries = scoredEntries(model);
  return runIndices(model)
    .filter((run) => run !== baseline)
    .flatMap((run): Reading[] => {
      const ratios = entries.flatMap((entry): Ratio[] => {
        const ratio = entry.ratios[run];
        return typeof ratio === 'number' && Number.isFinite(ratio) ? [{ entry, ratio }] : [];
      });
      const median = medianOf(ratios.map((item) => item.ratio));
      if (ratios.length === 0 || median === null) {
        return [];
      }

      const better = ratios.filter((item) => item.ratio > 1 + equalBand);
      const worse = ratios.filter((item) => item.ratio < 1 - equalBand);
      const equal = ratios.length - better.length - worse.length;
      const gain = better.reduce<Ratio | undefined>(
        (top, item) => (top && top.ratio >= item.ratio ? top : item),
        undefined,
      );
      const loss = worse.reduce<Ratio | undefined>(
        (low, item) => (low && low.ratio <= item.ratio ? low : item),
        undefined,
      );
      const varied = ratios.filter((item) => withinVariation(model, item.entry, run as RunIndex) !== null).length;
      const clear = clearShare * ratios.length;
      const meaning =
        better.length >= clear
          ? 'A clear gain across the tests.'
          : worse.length >= clear
            ? 'A clear loss across the tests.'
            : equal >= clear
              ? 'The runs perform alike: the differences stay small.'
              : 'Neither run does better throughout, so which one fits depends on the workload.';
      return [
        {
          kind: 'comparison',
          severity: 'notable',
          testId: null,
          run,
          scope: '',
          fact:
            `Did ${countsText(baselineLabel, ratios.length, better.length, worse.length, equal)}; ` +
            `the median difference is ${change(median)}.` +
            (gain ? ` Largest gain: ${entryLabel(gain.entry)} (${change(gain.ratio)}).` : '') +
            (loss ? ` Largest loss: ${entryLabel(loss.entry)} (${change(loss.ratio)}).` : '') +
            (varied > 0
              ? ` ${varied} of the differences ${varied === 1 ? 'is' : 'are'} smaller than how much the runs varied from second to second.`
              : ''),
          meaning,
          // The summary of a comparison leads its findings.
          weight: 1,
        },
      ];
    });
}
