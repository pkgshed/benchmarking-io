import { describe, expect, it } from 'vitest';
import { headline, modelOf, runReport, test } from '../../test/builders';
import type { HeadlineModel } from '../generated';
import { referenceReadings } from './reference';

/** A test and the twin it names, each with its headline value. */
function twins(
  kind: HeadlineModel['metricKind'],
  metric: string,
  value: number,
  twinValue: number,
  reference = 'twin',
) {
  return modelOf(
    runReport(
      [
        test('mixed/varied', metric, [], { reference, title: 'Varied test' }),
        test('twin', metric, [], { title: 'Twin test' }),
      ],
      { headlines: [headline('mixed/varied', kind, value), headline('twin', kind, twinValue)] },
    ),
  );
}

describe('referenceReadings', () => {
  it('reads how much an added load slows I/O down', () => {
    // Act
    const [reading] = referenceReadings(twins('latency', 'read.p99', 2.4e6, 120e3));

    // Assert
    expect(reading).toMatchObject({
      severity: 'notable',
      testId: 'mixed/varied',
      fact: 'Read p99 latency was 2.4 ms here, against 120 µs in Twin test: 20× as long.',
      meaning: 'The load that this test adds holds these I/Os up badly: they wait an order of magnitude longer.',
    });
  });

  it('reads a load that barely slows I/O down as information', () => {
    // Act
    const [reading] = referenceReadings(twins('latency', 'read.p99', 132e3, 120e3));

    // Assert
    expect(reading).toMatchObject({
      severity: 'info',
      meaning: 'The load that this test adds barely affects these I/Os.',
    });
  });

  it('reads how much of the speed of a shorter run a long run keeps', () => {
    // Act
    const [reading] = referenceReadings(twins('bandwidth', 'write.bandwidth', 960e6, 3.1e9));

    // Assert
    expect(reading).toMatchObject({
      severity: 'notable',
      fact: 'Write throughput reached 960 MB/s here, 31% of the 3.1 GB/s in Twin test.',
      meaning:
        'The drive keeps the speed of the shorter run only for a while, as when a fast cache fills or the drive heats up.',
    });
  });

  it('reads a long run that holds its speed', () => {
    // Act
    const [reading] = referenceReadings(twins('bandwidth', 'write.bandwidth', 2.95e9, 3.1e9));

    // Assert
    expect(reading?.meaning).toBe('The drive keeps the speed of the shorter run over the long run.');
  });

  it('stays silent when the run lacks the twin', () => {
    // Act
    const readings = referenceReadings(twins('latency', 'read.p99', 2.4e6, 120e3, 'latency/not-run'));

    // Assert
    expect(readings).toEqual([]);
  });
});
