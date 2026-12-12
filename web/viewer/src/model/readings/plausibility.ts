// Readings that question what a result measures: results faster than the
// link of the disk carries, and results that the CPU limited.
import * as format from '../../format';
import { runIndices } from '../access';
import type { DiskModel } from '../generated';
import type { Model } from '../view';
import { groupSites, ioNoun, type Reading, scopeOf } from './reading';

// A SATA link carries about 600 MB/s, and a spinning disk serves a few
// hundred random I/Os a second. Results beyond these limits, with some
// margin for measurement noise, came from something faster than the disk.
const sataBytesPerSecond = 600e6;
const spinningRandomIops = 1000;
const margin = 1.1;

const cacheMeaning =
  'A cache in front of the disk, such as the host of a virtual machine or a RAID controller, likely served the data, so the results describe that cache rather than the disk.';

interface Excess {
  readonly title: string;
  readonly direction: 'read' | 'write';
  readonly value: number;
}

const largest = (excesses: readonly Excess[]): Excess | undefined =>
  excesses.reduce<Excess | undefined>((top, excess) => (top && top.value >= excess.value ? top : excess), undefined);

const linksOf = (disks: readonly DiskModel[]): string =>
  disks.length === 1 ? 'the SATA link of the disk carries' : `the ${disks.length} SATA links of the disks carry`;

/** Results faster than the disks of a run can deliver over their link or with their spinning platters. */
export function linkReadings(model: Model): Reading[] {
  return runIndices(model).flatMap((run): Reading[] => {
    const disks = model.runs[run]?.target.disks ?? [];
    if (disks.length === 0) {
      return [];
    }
    const overSata = disks.every((disk) => disk.transport === 'ata');
    const spinning = disks.every((disk) => disk.rotational);
    // Only direct I/O reaches the disk; buffered I/O may come from the page cache.
    const sites = groupSites(model).filter((site) => site.run === run && site.group.params.direct === '1');
    const directions = sites.flatMap((site) =>
      site.group.directions.flatMap((direction) =>
        direction.name === 'read' || direction.name === 'write' ? [{ site, direction, name: direction.name }] : [],
      ),
    );

    const bandwidthLimit = margin * sataBytesPerSecond * disks.length;
    const tooFast = largest(
      directions.flatMap(({ site, direction, name }) =>
        overSata && format.isNumber(direction.bandwidth) && direction.bandwidth > bandwidthLimit
          ? [{ title: site.test.title || site.test.id, direction: name, value: direction.bandwidth }]
          : [],
      ),
    );
    const iopsLimit = margin * spinningRandomIops * disks.length;
    const tooManyIops = largest(
      directions.flatMap(({ site, direction, name }) =>
        spinning &&
        (site.group.params.rw ?? '').includes('rand') &&
        format.isNumber(direction.iops) &&
        direction.iops > iopsLimit
          ? [{ title: site.test.title || site.test.id, direction: name, value: direction.iops }]
          : [],
      ),
    );

    const reading = { kind: 'link', severity: 'warning', testId: null, run, scope: '', weight: 1 } as const;
    if (tooFast) {
      return [
        {
          ...reading,
          fact: `${format.sentence(ioNoun[tooFast.direction])} reached ${format.bandwidth(tooFast.value)} in ${tooFast.title}, more than ${linksOf(disks)} (about ${format.bandwidth(sataBytesPerSecond * disks.length)}).`,
          meaning: cacheMeaning,
        },
      ];
    }
    if (tooManyIops) {
      return [
        {
          ...reading,
          fact: `Random ${ioNoun[tooManyIops.direction]} reached ${format.iops(tooManyIops.value)} in ${tooManyIops.title}, while a spinning disk serves a few hundred a second.`,
          meaning: cacheMeaning,
        },
      ];
    }
    return [];
  });
}

// fio gives the CPU time of a job as a share of one CPU. A job near all
// of it kept its CPU busy for the whole run.
const busyCpuPercent = 90;
// The run-wide notice names this many tests, and counts the rest.
const namedTests = 3;

/** Tests whose job kept a CPU busy, so the CPU may have set the limit rather than the drive. */
export function cpuReadings(model: Model): Reading[] {
  const busy = groupSites(model).filter((site) => {
    const { userCpu, systemCpu, params } = site.group;
    const singleJob = (params.numjobs ?? '1') === '1';
    return singleJob && format.isNumber(userCpu) && format.isNumber(systemCpu) && userCpu + systemCpu >= busyCpuPercent;
  });

  const perTest = busy.map(
    (site): Reading => ({
      kind: 'cpu',
      severity: 'info',
      testId: site.test.id,
      run: site.run,
      scope: scopeOf(site.test, site.group),
      fact: `fio's job kept a CPU busy for the whole run (${format.trim(site.group.userCpu ?? 0, 1)}% user and ${format.trim(site.group.systemCpu ?? 0, 1)}% system time).`,
      meaning: 'The CPU likely set the limit of this result, not the drive.',
      weight: 0,
    }),
  );

  const perRun = runIndices(model).flatMap((run): Reading[] => {
    const titles = [...new Set(busy.filter((site) => site.run === run).map((site) => site.test.title || site.test.id))];
    const tested = model.tests.filter((test) => (test.results[run]?.groups.length ?? 0) > 0).length;
    // On tmpfs every job is busy by nature, and the run carries a notice about tmpfs.
    const onTmpfs = model.runs[run]?.target.fsType === 'tmpfs';
    if (titles.length === 0 || onTmpfs) {
      return [];
    }
    const named = titles.slice(0, namedTests).join(', ');
    const rest = titles.length > namedTests ? ` and ${titles.length - namedTests} more` : '';
    return [
      {
        kind: 'cpu',
        severity: 'warning',
        testId: null,
        run,
        scope: '',
        fact: `fio kept a CPU busy for the whole run in ${titles.length} of ${tested} tests: ${named}${rest}.`,
        meaning: `${titles.length === 1 ? 'Its result' : 'Their results'} may measure the CPU rather than the drive; the readings of each test say which job it was.`,
        weight: titles.length / Math.max(tested, 1),
      },
    ];
  });

  return [...perTest, ...perRun];
}
