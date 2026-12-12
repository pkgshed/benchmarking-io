// Readings of the latency distribution: how long the tail is, and how
// reads and writes wait in a mixed workload.
import * as format from '../../format';
import { directionOf } from '../access';
import type { DirectionModel } from '../generated';
import type { Model } from '../view';
import {
  directionSites,
  groupSites,
  ioNoun,
  percentileIndex,
  type Reading,
  scopeOf,
  strengthOf,
  times,
} from './reading';

/**
 * Whether a direction holds enough samples to back a percentile: at
 * least ten beyond it, so 1,000 for p99 and 10,000 for p99.9.
 */
export const backs = (direction: DirectionModel, percentile: number): boolean =>
  direction.latency.samples >= 10 / (1 - percentile / 100);

// Real latency distributions often reach several times their median in
// their tail, so only a tail at this multiple stands out. A latency test
// shows the tail of its headline direction at any length.
const notableTail = 10;

/** How much longer the slowest I/Os took than the typical one. */
export function tailReadings(model: Model): Reading[] {
  const [p50, p99, p999] = [50, 99, 99.9].map((percentile) => percentileIndex(model.percentiles, percentile));
  if (p50 === null || p50 === undefined || p99 === null || p99 === undefined) {
    return [];
  }
  return directionSites(model).flatMap((site): Reading[] => {
    const { direction } = site;
    const median = direction.latency.percentiles[p50];
    const at99 = backs(direction, 99) ? direction.latency.percentiles[p99] : null;
    const at999 =
      p999 !== null && p999 !== undefined && backs(direction, 99.9) ? direction.latency.percentiles[p999] : null;
    if (!format.isNumber(median) || median <= 0 || !format.isNumber(at99)) {
      return [];
    }

    const tail = format.isNumber(at999) ? at999 : at99;
    const ratio = tail / median;
    const isHeadline = site.test.metricKind === 'latency' && site.test.metricDirection === direction.name;
    // The steps of a sweep get a reading of their own, about the whole sweep.
    if (site.test.sweep !== '' || (ratio < notableTail && !isHeadline)) {
      return [];
    }
    const noun = ioNoun[direction.name];
    return [
      {
        kind: 'tail',
        severity: ratio >= notableTail ? 'notable' : 'info',
        testId: site.test.id,
        run: site.run,
        scope: scopeOf(site.test, site.group, direction.name),
        fact:
          `Half the ${noun} finished within ${format.latency(median)}; 1 in 100 took longer than ${format.latency(at99)}` +
          (format.isNumber(at999) ? `, and 1 in 1,000 longer than ${format.latency(at999)}.` : '.'),
        meaning:
          ratio >= notableTail
            ? `The slowest ${noun} wait ${times(ratio)} as long as typical ones, which latency-sensitive work such as a database feels more than the average.`
            : '',
        weight: strengthOf(ratio),
      },
    ];
  });
}

// Reads and writes of one mix that wait this many times as long as each
// other at p99 show on the test card; at the larger factor it is notable.
const shownAsymmetry = 2;
const notableAsymmetry = 4;

/** Whether reads or writes wait longer in a mixed workload. */
export function asymmetryReadings(model: Model): Reading[] {
  const p99 = percentileIndex(model.percentiles, 99);
  if (p99 === null) {
    return [];
  }
  return groupSites(model).flatMap((site): Reading[] => {
    const read = directionOf(site.group, 'read');
    const write = directionOf(site.group, 'write');
    const readP99 = read && backs(read, 99) ? read.latency.percentiles[p99] : null;
    const writeP99 = write && backs(write, 99) ? write.latency.percentiles[p99] : null;
    if (!format.isNumber(readP99) || !format.isNumber(writeP99) || readP99 <= 0 || writeP99 <= 0) {
      return [];
    }

    const writesSlower = writeP99 >= readP99;
    const ratio = writesSlower ? writeP99 / readP99 : readP99 / writeP99;
    if (ratio < shownAsymmetry) {
      return [];
    }
    const [slower, faster, slowerP99, fasterP99] = writesSlower
      ? ['Writes', 'reads', writeP99, readP99]
      : ['Reads', 'writes', readP99, writeP99];
    return [
      {
        kind: 'asymmetry',
        severity: ratio >= notableAsymmetry ? 'notable' : 'info',
        testId: site.test.id,
        run: site.run,
        scope: scopeOf(site.test, site.group),
        fact: `${slower} waited ${times(ratio)} as long as ${faster} at p99 (${format.latency(slowerP99)} against ${format.latency(fasterP99)}).`,
        meaning: writesSlower
          ? 'In this mix, writes hold the drive up more than reads, so write-heavy phases are felt first.'
          : 'Reads likely wait behind the writes, which the drive acknowledges from its cache before they reach flash.',
        weight: strengthOf(ratio),
      },
    ];
  });
}
