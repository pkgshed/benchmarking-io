// Readings of twin tests: a test that names in its job file the test it
// varies, such as the same I/O without an added load, or a shorter run of
// it. Latency tests read how much the added load slows the I/O down,
// throughput tests how much of the speed of the shorter run remains.
import * as format from '../../format';
import { metricName, runIndices } from '../access';
import type { EntryModel } from '../compare';
import type { Model, TestModel } from '../view';
import { type Reading, strengthOf, times } from './reading';

// Latency that grows by these factors under the added load does so
// noticeably, and by an order of magnitude.
const noticeableSlowdown = 2;
const severeSlowdown = 10;
const slightSlowdown = 1.25;
// Of the speed of the shorter run, a long run that keeps this share holds
// it; below the smaller share it keeps it only for a while.
const heldShare = 0.9;
const lostShare = 0.5;
// Below this share, the loss of speed is notable.
const notableShare = 0.8;

/** The one headline of a test; null when it has none or several, which would make the comparison ambiguous. */
function headlineOf(model: Model, testId: string): EntryModel | null {
  const entries = model.comparison.entries.filter((entry) => entry.testId === testId);
  return entries.length === 1 ? (entries[0] ?? null) : null;
}

function slowdownMeaning(ratio: number): string {
  if (ratio >= severeSlowdown) {
    return 'The load that this test adds holds these I/Os up badly: they wait an order of magnitude longer.';
  }
  if (ratio >= noticeableSlowdown) {
    return 'The load that this test adds slows these I/Os down noticeably.';
  }
  if (ratio >= slightSlowdown) {
    return 'The load that this test adds slows these I/Os down a little.';
  }
  return 'The load that this test adds barely affects these I/Os.';
}

function keptMeaning(share: number): string {
  if (share >= heldShare) {
    return 'The drive keeps the speed of the shorter run over the long run.';
  }
  if (share >= lostShare) {
    return 'The drive loses part of the speed of the shorter run over the long run.';
  }
  return 'The drive keeps the speed of the shorter run only for a while, as when a fast cache fills or the drive heats up.';
}

/** How a test compares with the test it varies, run by run. */
export function referenceReadings(model: Model): Reading[] {
  return model.tests.flatMap((test: TestModel) => {
    const reference = model.tests.find((candidate) => candidate.id === test.reference);
    const own = headlineOf(model, test.id);
    const twin = reference ? headlineOf(model, reference.id) : null;
    if (!reference || !own || !twin || own.metricKind !== twin.metricKind) {
      return [];
    }
    const referenceTitle = reference.title || reference.id;
    const name = metricName(test.metric);

    return runIndices(model).flatMap((run): Reading[] => {
      const value = own.values[run]?.value;
      const twinValue = twin.values[run]?.value;
      if (!format.isNumber(value) || !format.isNumber(twinValue) || value <= 0 || twinValue <= 0) {
        return [];
      }
      const reading = { kind: 'reference', testId: test.id, run, scope: '' } as const;

      if (own.metricKind === 'latency') {
        const ratio = value / twinValue;
        return [
          {
            ...reading,
            severity: ratio >= noticeableSlowdown ? 'notable' : 'info',
            fact:
              `${name} was ${format.latency(value)} here, against ${format.latency(twinValue)} in ${referenceTitle}: ` +
              (ratio >= 1 ? `${times(ratio)} as long.` : `${format.percent(ratio)} of it.`),
            meaning: slowdownMeaning(ratio),
            weight: strengthOf(ratio),
          },
        ];
      }

      const share = value / twinValue;
      const text = own.metricKind === 'bandwidth' ? format.bandwidth : format.iops;
      return [
        {
          ...reading,
          severity: share < notableShare ? 'notable' : 'info',
          fact: `${name} reached ${text(value)} here, ${format.percent(share)} of the ${text(twinValue)} in ${referenceTitle}.`,
          meaning: keptMeaning(share),
          weight: strengthOf(1 / share),
        },
      ];
    });
  });
}
