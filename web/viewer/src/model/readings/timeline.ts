// Readings of the per-second timelines: how steady a run stays, whether
// it drops for good, and where its latency spikes.
import * as format from '../../format';
import { measures } from '../access';
import type { AnalysisModel } from '../generated';
import type { Model } from '../view';
import {
  type DirectionSite,
  directionSites,
  medianOf,
  percentileIndex,
  type Reading,
  scopeOf,
  strengthOf,
  times,
} from './reading';

// A drop to half of the initial level or below is the typical fall of a
// drive whose fast write cache is full. A shallower lasting drop has
// other causes, such as heat or work inside the drive.
const cacheDropRatio = 0.5;

// Below half the median in the slowest 1 % of seconds, the drive paused
// or slowed down now and then; at almost nothing, it stalled.
const unsteadyConsistency = 0.5;
const stalledConsistency = 0.05;

function consistencyMeaning(site: DirectionSite, analysis: AnalysisModel): string {
  const meanings: string[] = [];
  const { initialMedian, steadyMedian, consistency } = analysis;
  if (analysis.cliff && format.isNumber(initialMedian) && format.isNumber(steadyMedian)) {
    const deep = steadyMedian <= cacheDropRatio * initialMedian;
    meanings.push(
      deep && site.direction.name === 'write'
        ? `Writes ran fast until the fast write cache of the drive filled, so ${format.decimalBytes(analysis.cliff.bytesBefore)} approximates its size.`
        : 'The drive slowed down for good, for example from heat or from work inside it, rather than from a full write cache.',
    );
  }
  if (format.isNumber(consistency) && consistency < stalledConsistency) {
    meanings.push('In at least one second in a hundred, the drive completed almost no I/O: it stalled.');
  } else if (format.isNumber(consistency) && consistency < unsteadyConsistency) {
    meanings.push('Some seconds ran at less than half the usual pace: the drive paused or slowed down now and then.');
  }
  return meanings.join(' ');
}

/** How a long run started, where it settled, how steady it stayed, and whether it dropped for good. */
export function consistencyReadings(model: Model): Reading[] {
  return directionSites(model).flatMap((site): Reading[] => {
    const analysis = site.direction.timeline?.analysis;
    if (!analysis) {
      return [];
    }
    const text = measures[analysis.measure].text;
    const cliff = analysis.cliff
      ? ` Throughput dropped for good after ${format.duration(analysis.cliff.timeS)}, once ${format.decimalBytes(analysis.cliff.bytesBefore)} had been transferred.`
      : ' No lasting drop.';
    const { initialMedian, steadyMedian, consistency } = analysis;
    const drop =
      analysis.cliff && format.isNumber(initialMedian) && format.isNumber(steadyMedian) && initialMedian > 0
        ? 1 - steadyMedian / initialMedian
        : 0;
    const unsteadiness = format.isNumber(consistency) ? 1 - consistency : 0;
    const isNotable = analysis.cliff !== null || (format.isNumber(consistency) && consistency < unsteadyConsistency);
    return [
      {
        kind: 'consistency',
        severity: isNotable ? 'notable' : 'info',
        testId: site.test.id,
        run: site.run,
        scope: scopeOf(site.test, site.group, site.direction.name),
        fact:
          `Started at ${text(initialMedian)} and settled at ${text(steadyMedian)} (median of the second half). ` +
          `The slowest 1 % of seconds ran at ${format.percent(consistency)} of that median.${cliff}`,
        meaning: consistencyMeaning(site, analysis),
        weight: Math.max(drop, unsteadiness),
      },
    ];
  });
}

// A latency spike is a second whose p99 latency exceeds this multiple of
// the typical p99 of the run.
const spikeFactor = 5;
// Spikes need enough seconds for a typical level to mean something.
const minimumSpikeSeconds = 30;
// Throughput dips with the spikes when it falls below this share of its
// median in most of the spiking seconds.
const dipRatio = 0.8;
// Spikes in at least this share of the seconds, or this far above the
// typical level, are notable.
const notableSpikeShare = 0.01;
const notableSpikeFactor = 20;

/** Seconds whose p99 latency spiked far above the typical level of the run. */
export function spikeReadings(model: Model): Reading[] {
  const p99 = percentileIndex(model.percentiles, 99);
  if (p99 === null) {
    return [];
  }
  return directionSites(model).flatMap((site): Reading[] => {
    const timeline = site.direction.timeline;
    const series = timeline?.latency[p99] ?? [];
    const seconds = series.flatMap((value, index) => (format.isNumber(value) && value > 0 ? [{ value, index }] : []));
    const typical = medianOf(seconds.map((second) => second.value));
    if (!timeline || seconds.length < minimumSpikeSeconds || typical === null) {
      return [];
    }

    const spikes = seconds.filter((second) => second.value > spikeFactor * typical);
    if (spikes.length === 0) {
      return [];
    }
    const peak = Math.max(...spikes.map((spike) => spike.value));
    const throughput = measures[site.test.metricKind === 'bandwidth' ? 'bandwidth' : 'iops'].series(timeline);
    const usualThroughput = medianOf(throughput.filter(format.isNumber));
    const dips = spikes.filter((spike) => {
      const value = throughput[spike.index];
      return usualThroughput !== null && format.isNumber(value) && value < dipRatio * usualThroughput;
    });
    const throughputDipped = dips.length > spikes.length / 2;
    const isNotable = spikes.length >= notableSpikeShare * seconds.length || peak >= notableSpikeFactor * typical;
    return [
      {
        kind: 'spikes',
        severity: isNotable ? 'notable' : 'info',
        testId: site.test.id,
        run: site.run,
        scope: scopeOf(site.test, site.group, site.direction.name),
        fact:
          `p99 latency rose above ${spikeFactor}× its typical ${format.latency(typical)} in ${spikes.length} of ${seconds.length} seconds, up to ${format.latency(peak)}` +
          (throughputDipped ? ', and throughput fell in the same seconds.' : ', while throughput held.'),
        meaning: throughputDipped
          ? 'The drive paused briefly, as it does for garbage collection or when it flushes a cache.'
          : `Single requests waited up to ${times(peak / typical)} longer than usual without slowing the run down.`,
        weight: strengthOf(peak / typical),
      },
    ];
  });
}
