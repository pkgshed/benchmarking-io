import { describe, expect, it } from 'vitest';
import { direction, group, latency, modelOf, runReport, test } from '../../test/builders';
import type { DirectionModel } from '../generated';
import { asymmetryReadings, tailReadings } from './latency';

const microseconds = 1000;

const modelWith = (metric: string, directions: readonly DirectionModel[]) =>
  modelOf(runReport([test('random/randread-4k', metric, [group('randread', directions)])]));

describe('tailReadings', () => {
  const read = (percentiles: Readonly<Record<number, number>>, samples?: number) =>
    direction('read', { latency: latency(percentiles, samples) });

  it.each([
    { name: 'a short tail of a throughput test', metric: 'read.iops', p50: 100, p99: 200 },
    { name: 'a tail of several medians, which is common', metric: 'read.iops', p50: 100, p99: 500 },
  ])('stays silent on $name', ({ metric, p50, p99 }) => {
    // Act
    const readings = tailReadings(modelWith(metric, [read({ 50: p50 * microseconds, 99: p99 * microseconds })]));

    // Assert
    expect(readings).toEqual([]);
  });

  it('reads a long tail as notable', () => {
    // Arrange
    const model = modelWith('read.iops', [
      read({ 50: 100 * microseconds, 99: 400 * microseconds, 99.9: 1200 * microseconds }),
    ]);

    // Act
    const [reading] = tailReadings(model);

    // Assert
    expect(reading).toMatchObject({
      severity: 'notable',
      scope: 'read',
      fact: 'Half the reads finished within 100 µs; 1 in 100 took longer than 400 µs, and 1 in 1,000 longer than 1.2 ms.',
      meaning:
        'The slowest reads wait 12× as long as typical ones, which latency-sensitive work such as a database feels more than the average.',
    });
  });

  it('leaves out a percentile that too few samples back', () => {
    // Arrange
    const model = modelWith('read.iops', [
      read({ 50: 100 * microseconds, 99: 1500 * microseconds, 99.9: 9000 * microseconds }, 5000),
    ]);

    // Act
    const [reading] = tailReadings(model);

    // Assert
    expect(reading?.fact).toBe('Half the reads finished within 100 µs; 1 in 100 took longer than 1.5 ms.');
  });

  it('shows the tail of the headline direction of a latency test however short it is', () => {
    // Act
    const [reading] = tailReadings(modelWith('read.p99', [read({ 50: 100 * microseconds, 99: 150 * microseconds })]));

    // Assert
    expect(reading).toMatchObject({ severity: 'info', meaning: '' });
  });

  it('stays silent on a short tail of another direction of a latency test', () => {
    // Arrange
    const write = direction('write', { latency: latency({ 50: 100 * microseconds, 99: 150 * microseconds }) });

    // Act
    const readings = tailReadings(modelWith('read.p99', [write]));

    // Assert
    expect(readings).toEqual([]);
  });

  it('leaves the steps of a sweep to the reading of the sweep', () => {
    // Arrange
    const step = group('qd1', [read({ 50: 100 * microseconds, 99: 5000 * microseconds })], { sweepValue: '1' });
    const model = modelOf(runReport([test('scaling/qd', 'read.iops', [step], { sweep: 'iodepth' })]));

    // Act
    const readings = tailReadings(model);

    // Assert
    expect(readings).toEqual([]);
  });

  it('stays silent when too few samples back p99', () => {
    // Act
    const readings = tailReadings(
      modelWith('read.p99', [read({ 50: 100 * microseconds, 99: 5000 * microseconds }, 500)]),
    );

    // Assert
    expect(readings).toEqual([]);
  });
});

describe('asymmetryReadings', () => {
  const mix = (readP99: number, writeP99: number) =>
    modelWith('read.iops', [
      direction('read', { latency: latency({ 99: readP99 * microseconds }) }),
      direction('write', { latency: latency({ 99: writeP99 * microseconds }) }),
    ]);

  it.each([
    {
      name: 'writes that wait longer',
      readP99: 300,
      writeP99: 1200,
      want: {
        severity: 'notable',
        fact: 'Writes waited 4× as long as reads at p99 (1.2 ms against 300 µs).',
        meaning: 'In this mix, writes hold the drive up more than reads, so write-heavy phases are felt first.',
      },
    },
    {
      name: 'reads that wait longer',
      readP99: 500,
      writeP99: 200,
      want: {
        severity: 'info',
        fact: 'Reads waited 2.5× as long as writes at p99 (500 µs against 200 µs).',
        meaning:
          'Reads likely wait behind the writes, which the drive acknowledges from its cache before they reach flash.',
      },
    },
  ])('reads $name', ({ readP99, writeP99, want }) => {
    // Act
    const [reading] = asymmetryReadings(mix(readP99, writeP99));

    // Assert
    expect(reading).toMatchObject(want);
  });

  it('stays silent when reads and writes wait alike', () => {
    // Act
    const readings = asymmetryReadings(mix(300, 450));

    // Assert
    expect(readings).toEqual([]);
  });
});
