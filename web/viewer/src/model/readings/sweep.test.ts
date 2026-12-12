import { describe, expect, it } from 'vitest';
import { direction, group, latency, modelOf, runReport, test } from '../../test/builders';
import type { TestReport } from '../generated';
import { saturationReadings } from './sweep';

const microseconds = 1000;

/** A sweep with one group per step: its value, its IOPS and its p99 latency in µs. */
function sweepModel(sweep: TestReport['sweep'], steps: readonly (readonly [string, number, number])[]) {
  const groups = steps.map(([value, iops, p99]) =>
    group(`step-${value}`, [direction('read', { iops, latency: latency({ 99: p99 * microseconds }) })], {
      sweepValue: value,
    }),
  );
  return modelOf(runReport([test('scaling/sweep', 'read.iops', groups, { sweep })]));
}

describe('saturationReadings', () => {
  it('finds the sweet spot of a queue depth sweep', () => {
    // Arrange
    const model = sweepModel('iodepth', [
      ['1', 100_000, 50],
      ['2', 180_000, 60],
      ['4', 300_000, 80],
      ['8', 400_000, 120],
      ['16', 410_000, 300],
    ]);

    // Act
    const [reading] = saturationReadings(model);

    // Assert
    expect(reading).toMatchObject({
      severity: 'notable',
      fact: 'Throughput reached 90% of its best at QD 8 (400k IOPS); QD 16 adds 2.5% while p99 latency grows 2.5×.',
      meaning: 'Beyond QD 8, more queued I/Os mostly wait longer rather than finish sooner, so QD 8 is the sweet spot.',
    });
  });

  it('reads a cheap next step as information', () => {
    // Arrange
    const model = sweepModel('numjobs', [
      ['1', 100_000, 50],
      ['2', 380_000, 60],
      ['4', 400_000, 70],
    ]);

    // Act
    const [reading] = saturationReadings(model);

    // Assert
    expect(reading).toMatchObject({
      severity: 'info',
      fact: 'Throughput reached 90% of its best at 2 jobs (380k IOPS); 4 jobs adds 5.3% while p99 latency grows 1.2×.',
      meaning: '',
    });
  });

  it('says when throughput still rose at the last step', () => {
    // Arrange
    const model = sweepModel('iodepth', [
      ['1', 100_000, 50],
      ['2', 200_000, 60],
      ['4', 400_000, 70],
    ]);

    // Act
    const [reading] = saturationReadings(model);

    // Assert
    expect(reading).toMatchObject({
      fact: 'Throughput still rose at the largest step tested, QD 4: 400k IOPS.',
      meaning: 'The drive may go further with a deeper queue.',
    });
  });

  it('reads where a block size sweep levels off', () => {
    // Arrange
    const model = sweepModel('bs', [
      ['4k', 100_000, 50],
      ['64k', 95_000, 60],
      ['1m', 96_000, 70],
    ]);

    // Act
    const [reading] = saturationReadings(model);

    // Assert
    expect(reading?.fact).toBe('Throughput levels off from 4 KiB at 100k IOPS.');
  });

  it('stays silent with fewer than three steps', () => {
    // Arrange
    const model = sweepModel('iodepth', [
      ['1', 100_000, 50],
      ['2', 200_000, 60],
    ]);

    // Act
    const readings = saturationReadings(model);

    // Assert
    expect(readings).toEqual([]);
  });
});
