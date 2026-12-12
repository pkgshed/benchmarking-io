import { describe, expect, it } from 'vitest';
import { direction, group, modelOf, runReport, test } from '../../test/builders';
import { pageCacheReadings } from './cache';

/** A cache test with a buffered and a direct group, in bytes per second. */
function cacheModel(metric: string, buffered: number, direct: number | null) {
  const name = metric.startsWith('write') ? 'write' : 'read';
  const groups = [
    group('buffered', [direction(name, { bandwidth: buffered })], { params: { direct: '0' } }),
    ...(direct === null
      ? []
      : [group('direct', [direction(name, { bandwidth: direct })], { params: { direct: '1' } })]),
  ];
  return modelOf(runReport([test('cache/seq-1m', metric, groups)]));
}

describe('pageCacheReadings', () => {
  it.each([
    {
      name: 'reads that the page cache speeds up',
      metric: 'read.bandwidth',
      buffered: 1.2e9,
      direct: 500e6,
      want: {
        severity: 'notable',
        fact: 'Through the page cache, reads ran 2.4× as fast as with O_DIRECT (1.2 GB/s against 500 MB/s).',
        meaning: 'Read-ahead and caching in the kernel pay off for this access pattern.',
      },
    },
    {
      name: 'reads that the page cache slows down',
      metric: 'read.bandwidth',
      buffered: 400e6,
      direct: 500e6,
      want: {
        severity: 'info',
        fact: 'Through the page cache, reads ran at 80% of the O_DIRECT speed (400 MB/s against 500 MB/s).',
        meaning: 'The page cache costs more than it saves here, for example by copying every block through memory.',
      },
    },
    {
      name: 'writes collected in memory',
      metric: 'write.bandwidth',
      buffered: 750e6,
      direct: 500e6,
      want: {
        severity: 'info',
        meaning:
          'The kernel collects the writes in memory and writes them out later, so this speed is partly the speed of memory.',
      },
    },
    {
      name: 'a page cache that makes little difference',
      metric: 'read.bandwidth',
      buffered: 510e6,
      direct: 500e6,
      want: { meaning: 'The page cache makes little difference here.' },
    },
  ])('reads $name', ({ metric, buffered, direct, want }) => {
    // Act
    const [reading] = pageCacheReadings(cacheModel(metric, buffered, direct));

    // Assert
    expect(reading).toMatchObject(want);
  });

  it('stays silent without a direct group', () => {
    // Act
    const readings = pageCacheReadings(cacheModel('read.bandwidth', 1.2e9, null));

    // Assert
    expect(readings).toEqual([]);
  });
});
