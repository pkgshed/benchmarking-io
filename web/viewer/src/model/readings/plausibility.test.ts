import { describe, expect, it } from 'vitest';
import { direction, group, modelOf, runReport, test } from '../../test/builders';
import type { DiskModel, GroupModel, TargetModel } from '../generated';
import { cpuReadings, linkReadings } from './plausibility';

const disk = (transport: string, rotational: boolean): DiskModel => ({
  name: 'sda',
  model: 'QEMU HARDDISK',
  firmware: '',
  transport,
  sizeBytes: 0,
  rotational,
  scheduler: '',
  writeCache: '',
  discard: false,
});

const blockDevice = (disks: readonly DiskModel[]): TargetModel => ({
  kind: 'block-device',
  path: '/dev/sda',
  fsType: '',
  mountOptions: '',
  device: 'sda',
  disks: [...disks],
});

const runOn = (target: TargetModel, groups: readonly GroupModel[], metric = 'read.bandwidth') =>
  modelOf(runReport([test('peak/seq-read', metric, groups, { title: 'Sequential read' })], { run: { target } }));

const reading = (bandwidth: number, direct: string) =>
  group('seq-read', [direction('read', { bandwidth })], { params: { direct, rw: 'read' } });

describe('linkReadings', () => {
  it('warns about reads faster than a SATA link carries', () => {
    // Arrange
    const model = runOn(blockDevice([disk('ata', true)]), [reading(3.01e9, '1')]);

    // Act
    const [warning] = linkReadings(model);

    // Assert
    expect(warning).toMatchObject({
      severity: 'warning',
      testId: null,
      fact: 'Reads reached 3.01 GB/s in Sequential read, more than the SATA link of the disk carries (about 600 MB/s).',
      meaning:
        'A cache in front of the disk, such as the host of a virtual machine or a RAID controller, likely served the data, so the results describe that cache rather than the disk.',
    });
  });

  it('warns about random I/O faster than a spinning disk serves', () => {
    // Arrange
    const randomRead = group('randread', [direction('read', { iops: 50_000, bandwidth: 200e6 })], {
      params: { direct: '1', rw: 'randread' },
    });

    // Act
    const [warning] = linkReadings(runOn(blockDevice([disk('ata', true)]), [randomRead], 'read.iops'));

    // Assert
    expect(warning?.fact).toBe(
      'Random reads reached 50k IOPS in Sequential read, while a spinning disk serves a few hundred a second.',
    );
  });

  it.each([
    { name: 'buffered reads', disks: [disk('ata', false)], direct: '0', bandwidth: 3e9 },
    { name: 'an NVMe drive', disks: [disk('nvme', false)], direct: '1', bandwidth: 3e9 },
    {
      name: 'two SATA disks within their links',
      disks: [disk('ata', false), disk('ata', false)],
      direct: '1',
      bandwidth: 1e9,
    },
    { name: 'a target without known disks', disks: [], direct: '1', bandwidth: 3e9 },
  ])('stays silent on $name', ({ disks, direct, bandwidth }) => {
    // Act
    const readings = linkReadings(runOn(blockDevice(disks), [reading(bandwidth, direct)]));

    // Assert
    expect(readings).toEqual([]);
  });
});

describe('cpuReadings', () => {
  const busy = (fields: Partial<GroupModel> = {}) =>
    group('randread', [direction('read', { iops: 300_000 })], { userCpu: 31.8, systemCpu: 68.1, ...fields });

  it('reads a busy job on its test and warns about the run', () => {
    // Act
    const readings = cpuReadings(runOn(blockDevice([disk('nvme', false)]), [busy()], 'read.iops'));

    // Assert
    expect(readings).toMatchObject([
      {
        severity: 'info',
        testId: 'peak/seq-read',
        fact: "fio's job kept a CPU busy for the whole run (31.8% user and 68.1% system time).",
        meaning: 'The CPU likely set the limit of this result, not the drive.',
      },
      {
        severity: 'warning',
        testId: null,
        fact: 'fio kept a CPU busy for the whole run in 1 of 1 tests: Sequential read.',
      },
    ]);
  });

  it('leaves out preparation jobs', () => {
    // Arrange
    const fill = test('prepare/fill', 'write.bandwidth', [busy()]);

    // Act
    const readings = cpuReadings(modelOf(runReport([fill], { run: { target: blockDevice([disk('nvme', false)]) } })));

    // Assert
    expect(readings).toEqual([]);
  });

  it('does not warn about the run on tmpfs', () => {
    // Arrange
    const tmpfs: TargetModel = { ...blockDevice([]), kind: 'filesystem', fsType: 'tmpfs' };

    // Act
    const readings = cpuReadings(runOn(tmpfs, [busy()], 'read.iops'));

    // Assert
    expect(readings.map((item) => item.severity)).toEqual(['info']);
  });

  it.each([
    { name: 'a job with CPU to spare', fields: { userCpu: 20, systemCpu: 40 } },
    { name: 'several jobs, whose CPU time fio reports together', fields: { params: { numjobs: '4' } } },
  ])('stays silent on $name', ({ fields }) => {
    // Act
    const readings = cpuReadings(runOn(blockDevice([disk('nvme', false)]), [busy(fields)], 'read.iops'));

    // Assert
    expect(readings).toEqual([]);
  });
});
