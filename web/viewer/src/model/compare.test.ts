import { describe, expect, it } from 'vitest';
import { compareRuns } from './compare';
import type { HeadlineModel } from './generated';

const headline = (
  testId: string,
  category: string,
  metricKind: HeadlineModel['metricKind'],
  value: number,
): HeadlineModel => ({
  testId,
  title: testId,
  category,
  group: '',
  metric: metricKind === 'latency' ? 'read.p99' : 'read.iops',
  metricKind,
  value,
  at: '',
});

const ranks: Readonly<Record<string, number>> = { random: 2, latency: 4, prepare: 10 };
const order = { rankOf: (category: string) => ranks[category] ?? 99, titleOf: (category: string) => category };

describe('compareRuns', () => {
  it('scores ratios to the baseline, orienting latency so higher is better', () => {
    // Arrange
    const baseline = [
      headline('random/read', 'random', 'iops', 100e3),
      headline('latency/qd1', 'latency', 'latency', 100e3),
      headline('prepare/fill', 'prepare', 'bandwidth', 1e9),
    ];
    const faster = [
      headline('random/read', 'random', 'iops', 200e3),
      headline('latency/qd1', 'latency', 'latency', 50e3),
      headline('prepare/fill', 'prepare', 'bandwidth', 4e9),
    ];
    const partial = [headline('random/read', 'random', 'iops', 50e3)];

    // Act
    const comparison = compareRuns([baseline, faster, partial], 0, order);

    // Assert
    expect(comparison.entries.map((entry) => entry.testId)).toEqual(['random/read', 'latency/qd1', 'prepare/fill']);
    expect(comparison.entries[1]?.ratios).toEqual([1, 2, null]);
    expect(comparison.scores[0]?.overall).toBeCloseTo(1);
    // Twice the IOPS and half the latency both count as 2; the fill job is not scored.
    expect(comparison.scores[1]?.overall).toBeCloseTo(2);
    expect(comparison.scores[1]?.entries).toBe(2);
    expect(comparison.scores[1]?.categories.map((category) => category.category)).toEqual(['random', 'latency']);
    expect(comparison.scores[2]?.overall).toBeCloseTo(0.5);
    expect(comparison.scores[2]?.entries).toBe(1);
  });

  it('sorts entries by category rank, keeping first appearance within a category', () => {
    // Arrange
    const run = [
      headline('latency/qd1', 'latency', 'latency', 1),
      headline('random/b', 'random', 'iops', 1),
      headline('random/a', 'random', 'iops', 1),
    ];

    // Act
    const comparison = compareRuns([run], 0, order);

    // Assert
    expect(comparison.entries.map((entry) => entry.testId)).toEqual(['random/b', 'random/a', 'latency/qd1']);
  });

  it('gives no ratio where the baseline lacks a value or a value is zero', () => {
    // Arrange
    const baseline = [headline('random/read', 'random', 'iops', 0)];
    const other = [headline('random/read', 'random', 'iops', 100), headline('random/write', 'random', 'iops', 100)];

    // Act
    const comparison = compareRuns([baseline, other], 0, order);

    // Assert
    expect(comparison.entries.map((entry) => entry.ratios)).toEqual([
      [null, null],
      [null, null],
    ]);
    expect(comparison.scores[1]?.overall).toBeNull();
  });
});
