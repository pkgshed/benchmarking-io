// All readings of a page, and the few that the conclusion of the report
// lists as its findings.
import type { RunIndex } from '../access';
import type { Model } from '../view';
import { pageCacheReadings } from './cache';
import { comparisonReadings } from './comparison';
import { thermalReadings, wearReadings } from './drive';
import { durabilityReadings } from './durability';
import { asymmetryReadings, tailReadings } from './latency';
import { cpuReadings, linkReadings } from './plausibility';
import { byImportance, type Reading } from './reading';
import { referenceReadings } from './reference';
import { saturationReadings } from './sweep';
import { consistencyReadings, spikeReadings } from './timeline';
import { variationReadings } from './variation';

export type { Reading, Severity } from './reading';

// The order of the readers is the order of the readings on a test card.
const readers: readonly ((model: Model) => Reading[])[] = [
  comparisonReadings,
  linkReadings,
  referenceReadings,
  saturationReadings,
  pageCacheReadings,
  durabilityReadings,
  tailReadings,
  asymmetryReadings,
  consistencyReadings,
  spikeReadings,
  thermalReadings,
  variationReadings,
  cpuReadings,
  wearReadings,
];

/** Every reading of the page, in the order of the readers, and within one reader in page order. */
export const readingsOf = (model: Model): Reading[] => readers.flatMap((read) => read(model));

// The findings stay a short list, and no kind of reading crowds out the
// others. One test shows one finding of a kind, from the run in which it
// is strongest; its card holds the readings of all runs.
const findingsLimit = 6;
const findingsPerKind = 2;

const sameFinding = (a: Reading, b: Reading): boolean => a.kind === b.kind && a.testId === b.testId;

/**
 * The most important readings about tests and about the comparison, for
 * the conclusion. Warnings about a whole run are notices instead, and
 * readings of hidden runs stay out.
 */
export function findingsOf(readings: readonly Reading[], isVisible: (run: RunIndex) => boolean): Reading[] {
  const candidates = readings
    .filter((reading) => reading.severity !== 'info')
    .filter((reading) => reading.testId !== null || reading.severity !== 'warning')
    .filter((reading) => reading.run === null || isVisible(reading.run))
    .sort(byImportance);
  const strongest = candidates.filter(
    (reading, index) => !candidates.slice(0, index).some((earlier) => sameFinding(earlier, reading)),
  );
  return strongest
    .filter(
      (reading, index) =>
        strongest.slice(0, index).filter((earlier) => earlier.kind === reading.kind).length < findingsPerKind,
    )
    .slice(0, findingsLimit);
}

/** What the page knows about a whole run beyond its findings and notices, for the run details. */
export const runReadingsOf = (readings: readonly Reading[], run: RunIndex): Reading[] =>
  readings.filter((reading) => reading.testId === null && reading.severity === 'info' && reading.run === run);

/** Warnings about a whole run, which the overview shows as notices. */
export const runWarningsOf = (readings: readonly Reading[], run: RunIndex): Reading[] =>
  readings.filter((reading) => reading.testId === null && reading.severity === 'warning' && reading.run === run);
