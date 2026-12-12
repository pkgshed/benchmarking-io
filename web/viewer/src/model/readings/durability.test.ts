import { describe, expect, it } from 'vitest';
import { direction, group, latency, modelOf, runReport, test } from '../../test/builders';
import type { DirectionModel, TargetModel } from '../generated';
import { durabilityReadings } from './durability';

const microseconds = 1000;

const target = (fsType: string): TargetModel => ({
  kind: 'filesystem',
  path: '/mnt/bench',
  fsType,
  mountOptions: '',
  device: 'nvme0n1',
  disks: [],
});

function durableModel(sync: string, directions: readonly DirectionModel[], fsType = 'ext4') {
  return modelOf(
    runReport([test('durability/write-fdatasync', 'sync.p99', [group('wal', directions, { params: { sync } })])], {
      run: { target: target(fsType) },
    }),
  );
}

const flushes = (p50: number, p99: number) =>
  direction('sync', { latency: latency({ 50: p50 * microseconds, 99: p99 * microseconds }) });

describe('durabilityReadings', () => {
  it('reads the rate of synced writes', () => {
    // Arrange
    const model = durableModel('fdatasync every 1', [direction('write', { iops: 4100 }), flushes(200, 400)]);

    // Act
    const [reading] = durabilityReadings(model);

    // Assert
    expect(reading).toMatchObject({
      severity: 'info',
      fact: 'About 4.1k synced writes per second; each flush took 200 µs on average and 400 µs at p99.',
      meaning: '',
    });
  });

  it('counts flushes that follow several writes', () => {
    // Arrange
    const model = durableModel('fdatasync every 32', [direction('write', { iops: 4000 }), flushes(200, 400)]);

    // Act
    const [reading] = durabilityReadings(model);

    // Assert
    expect(reading?.fact).toBe(
      'About 125 flushes per second, one after every 32 writes; each took 200 µs on average and 400 µs at p99.',
    );
  });

  it('times synchronous writes whole', () => {
    // Arrange
    const write = direction('write', {
      iops: 2000,
      latency: latency({ 50: 500 * microseconds, 99: 900 * microseconds }),
    });

    // Act
    const [reading] = durabilityReadings(durableModel('O_DSYNC', [write]));

    // Assert
    expect(reading?.fact).toBe(
      'About 2k synchronous writes per second; each took 500 µs on average and 900 µs at p99.',
    );
  });

  it('warns about flushes too fast to persist', () => {
    // Arrange
    const model = durableModel('fdatasync every 1', [direction('write', { iops: 40_000 }), flushes(20, 40)]);

    // Act
    const [reading] = durabilityReadings(model);

    // Assert
    expect(reading?.severity).toBe('warning');
    expect(reading?.meaning).toContain('acknowledged them before the data reached flash');
  });

  it('does not warn about fast flushes on tmpfs', () => {
    // Arrange
    const model = durableModel('fdatasync every 1', [direction('write', { iops: 40_000 }), flushes(20, 40)], 'tmpfs');

    // Act
    const [reading] = durabilityReadings(model);

    // Assert
    expect(reading).toMatchObject({ severity: 'info', meaning: '' });
  });

  it('stays silent on writes without flushes', () => {
    // Act
    const readings = durabilityReadings(durableModel('', [direction('write', { iops: 4000 })]));

    // Assert
    expect(readings).toEqual([]);
  });
});
