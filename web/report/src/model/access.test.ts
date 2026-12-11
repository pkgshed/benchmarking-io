import { describe, expect, it } from 'vitest';
import { findTest, loadFixture } from '../test/fixture';
import {
  directionsOf,
  groupThroughput,
  measures,
  metricName,
  ninesOf,
  paramsText,
  percentileOfNines,
  type RunIndex,
  resultOf,
  sweepLabels,
  throughputMeasure,
  timelineEnd,
} from './access';

const firstRun = 0 as RunIndex;

describe('model access', () => {
  it('labels sweep points with the swept option', () => {
    // Arrange
    const test = findTest(loadFixture(), 'scaling/qd-randread-4k');

    // Act
    const labels = sweepLabels(test);

    // Assert
    expect(labels).toEqual(['1', '2', '4', '8', '16', '32', '64']);
  });

  it('lists directions in a fixed order', () => {
    // Arrange
    const test = findTest(loadFixture(), 'durability/write-4k-fdatasync');

    // Act
    const all = directionsOf(test);
    const withThroughput = directionsOf(test, (direction) => direction.name !== 'sync');

    // Assert
    expect(all).toEqual(['write', 'sync']);
    expect(withThroughput).toEqual(['write']);
  });

  it('sums throughput over directions but not sync', () => {
    // Arrange
    const test = findTest(loadFixture(), 'durability/write-4k-fdatasync');
    const group = resultOf(test, firstRun)?.groups[0];

    // Act
    const iops = groupThroughput(group, measures.iops);

    // Assert
    expect(iops).toBe(group?.directions.find((direction) => direction.name === 'write')?.iops);
  });

  it('draws bandwidth tests in bytes per second and others in IOPS', () => {
    // Arrange
    const model = loadFixture();

    // Act
    const cache = throughputMeasure(findTest(model, 'cache/seq-read-1m'));
    const random = throughputMeasure(findTest(model, 'random/randread-4k-qd32'));

    // Assert
    expect(cache.label).toBe('throughput');
    expect(random.label).toBe('IOPS');
  });

  it('describes a workload in one line', () => {
    // Arrange
    const test = findTest(loadFixture(), 'random/randread-4k-qd32');

    // Act
    const text = paramsText(resultOf(test, firstRun)?.groups[0]);

    // Assert
    expect(text).toBe('randread · 4 KiB · QD32 · 1 job · libaio · O_DIRECT');
  });

  it('names metrics for captions', () => {
    // Act
    const names = ['read.p99', 'total.iops', 'write.bandwidth'].map(metricName);

    // Assert
    expect(names).toEqual(['Read p99 latency', 'Total IOPS', 'Write throughput']);
  });

  it('ends a timeline at the last sample of any run', () => {
    // Arrange
    const test = findTest(loadFixture(), 'random/randread-4k-qd32');
    const times = test.results.flatMap((result) => result?.groups[0]?.directions[0]?.timeline?.t ?? []);

    // Act
    const end = timelineEnd(test);

    // Assert
    expect(end).toBe(Math.ceil(Math.max(...times.map(Number))));
  });

  it('places p90, p99 and p99.9 a decade apart', () => {
    // Act
    const positions = [90, 99, 99.9].map(ninesOf);

    // Assert
    expect(positions[0]).toBeCloseTo(10);
    expect(positions[1]).toBeCloseTo(100);
    expect(positions[2]).toBeCloseTo(1000);
    expect(percentileOfNines(1000)).toBeCloseTo(99.9);
  });
});
