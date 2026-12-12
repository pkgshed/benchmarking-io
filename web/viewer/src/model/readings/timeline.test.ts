import { describe, expect, it } from 'vitest';
import { direction, group, modelOf, runReport, test, timeline } from '../../test/builders';
import type { AnalysisModel, DirectionModel } from '../generated';
import { consistencyReadings, spikeReadings } from './timeline';

const analysed = (name: DirectionModel['name'], analysis: Partial<AnalysisModel>) =>
  direction(name, {
    timeline: {
      ...timeline({ bandwidth: [1] }),
      analysis: {
        measure: 'bandwidth',
        samples: 180,
        initialMedian: null,
        steadyMedian: null,
        steadyP1: null,
        steadyP99: null,
        consistency: null,
        cliff: null,
        ...analysis,
      },
    },
  });

const modelWith = (...directions: DirectionModel[]) =>
  modelOf(runReport([test('sustained/seq-write', 'write.bandwidth', [group('seq-write', directions)])]));

describe('consistencyReadings', () => {
  it('stays silent without an analysis', () => {
    // Act
    const readings = consistencyReadings(modelWith(direction('write')));

    // Assert
    expect(readings).toEqual([]);
  });

  it('reads a steady run that slows down now and then', () => {
    // Arrange
    const model = modelWith(analysed('write', { initialMedian: 3.01e9, steadyMedian: 2.96e9, consistency: 0.177 }));

    // Act
    const [reading] = consistencyReadings(model);

    // Assert
    expect(reading).toMatchObject({
      severity: 'notable',
      scope: 'write',
      fact: 'Started at 3.01 GB/s and settled at 2.96 GB/s (median of the second half). The slowest 1 % of seconds ran at 17.7% of that median. No lasting drop.',
      meaning: 'Some seconds ran at less than half the usual pace: the drive paused or slowed down now and then.',
    });
  });

  it('does not blame the write cache for a shallow drop', () => {
    // Arrange
    const model = modelWith(
      analysed('write', {
        initialMedian: 194e6,
        steadyMedian: 150e6,
        consistency: 0,
        cliff: { timeS: 7, bytesBefore: 1.2e9 },
      }),
    );

    // Act
    const [reading] = consistencyReadings(model);

    // Assert
    expect(reading?.fact).toContain('Throughput dropped for good after 7s, once 1.2 GB had been transferred.');
    expect(reading?.meaning).toBe(
      'The drive slowed down for good, for example from heat or from work inside it, rather than from a full write cache. ' +
        'In at least one second in a hundred, the drive completed almost no I/O: it stalled.',
    );
  });

  it('names the write cache for a deep drop of writes', () => {
    // Arrange
    const model = modelWith(
      analysed('write', {
        initialMedian: 3e9,
        steadyMedian: 1e9,
        consistency: 0.9,
        cliff: { timeS: 40, bytesBefore: 120e9 },
      }),
    );

    // Act
    const [reading] = consistencyReadings(model);

    // Assert
    expect(reading?.meaning).toBe(
      'Writes ran fast until the fast write cache of the drive filled, so 120 GB approximates its size.',
    );
  });

  it('does not name a write cache for reads', () => {
    // Arrange
    const model = modelWith(
      analysed('read', {
        initialMedian: 3e9,
        steadyMedian: 1e9,
        consistency: 0.9,
        cliff: { timeS: 40, bytesBefore: 1e9 },
      }),
    );

    // Act
    const [reading] = consistencyReadings(model);

    // Assert
    expect(reading?.meaning).toContain('rather than from a full write cache');
  });

  it('keeps an ordinary steady run as information', () => {
    // Arrange
    const model = modelWith(analysed('write', { initialMedian: 1e9, steadyMedian: 1e9, consistency: 0.95 }));

    // Act
    const [reading] = consistencyReadings(model);

    // Assert
    expect(reading).toMatchObject({ severity: 'info', meaning: '' });
  });
});

const second = 100_000;
const steadyLatency = (seconds: number) => Array.from({ length: seconds }, () => second);

describe('spikeReadings', () => {
  const modelOfTimeline = (p99: number[], iops: number[]) =>
    modelOf(
      runReport([
        test('random/randwrite-4k', 'write.iops', [
          group('randwrite', [direction('write', { timeline: timeline({ p99, iops }) })]),
        ]),
      ]),
    );

  it('stays silent on a short timeline', () => {
    // Arrange
    const p99 = [...steadyLatency(10), 50 * second];

    // Act
    const readings = spikeReadings(
      modelOfTimeline(
        p99,
        Array.from({ length: p99.length }, () => 1000),
      ),
    );

    // Assert
    expect(readings).toEqual([]);
  });

  it('stays silent without spikes', () => {
    // Act
    const readings = spikeReadings(
      modelOfTimeline(
        steadyLatency(60),
        Array.from({ length: 60 }, () => 1000),
      ),
    );

    // Assert
    expect(readings).toEqual([]);
  });

  it('reads spikes while throughput holds', () => {
    // Arrange
    const p99 = steadyLatency(60);
    p99[10] = 10 * second;
    p99[40] = 30 * second;

    // Act
    const [reading] = spikeReadings(
      modelOfTimeline(
        p99,
        Array.from({ length: 60 }, () => 1000),
      ),
    );

    // Assert
    expect(reading).toMatchObject({
      severity: 'notable',
      fact: 'p99 latency rose above 5× its typical 100 µs in 2 of 60 seconds, up to 3 ms, while throughput held.',
      meaning: 'Single requests waited up to 30× longer than usual without slowing the run down.',
    });
  });

  it('reads spikes that stall the throughput as pauses of the drive', () => {
    // Arrange
    const p99 = steadyLatency(60);
    const iops = Array.from({ length: 60 }, () => 1000);
    for (const index of [10, 30, 50]) {
      p99[index] = 10 * second;
      iops[index] = 100;
    }

    // Act
    const [reading] = spikeReadings(modelOfTimeline(p99, iops));

    // Assert
    expect(reading?.fact).toContain('and throughput fell in the same seconds.');
    expect(reading?.meaning).toBe(
      'The drive paused briefly, as it does for garbage collection or when it flushes a cache.',
    );
  });
});
