// Readings of durable writes: how many commits a second the drive takes,
// and whether its flushes are fast enough to doubt that they persist.
import * as format from '../../format';
import { directionOf } from '../access';
import type { GroupModel } from '../generated';
import type { Model } from '../view';
import { groupSites, percentileIndex, type Reading, scopeOf, strengthOf } from './reading';

// Persisting data to flash takes longer than this even on fast drives,
// unless something in front of the flash acknowledges the flush: power-
// loss protection or a cache. The value needs checking against more
// drives as runs come in.
const fastFlushNs = 100_000;

/** How many writes one flush follows, from fio options such as "fdatasync every 32"; null without flushes. */
export function writesPerFlush(group: GroupModel): number | null {
  const every = /(?:fsync|fdatasync) every (\d+)/.exec(group.params.sync ?? '');
  return every?.[1] ? Number(every[1]) : null;
}

/** Whether every write of a group is synchronous, as with O_DSYNC or O_SYNC. */
export const writesAreSynchronous = (group: GroupModel): boolean => /O_D?SYNC/.test(group.params.sync ?? '');

/** The commit rate of durable writes, and whether the flushes are suspiciously fast. */
export function durabilityReadings(model: Model): Reading[] {
  const [p50, p99] = [50, 99].map((percentile) => percentileIndex(model.percentiles, percentile));
  return groupSites(model).flatMap((site): Reading[] => {
    const write = directionOf(site.group, 'write');
    const sync = directionOf(site.group, 'sync');
    const perFlush = writesPerFlush(site.group);
    const synchronous = writesAreSynchronous(site.group);
    // With flushes, the sync direction times them; synchronous writes are timed whole.
    const timed = sync ?? (synchronous ? write : undefined);
    if (!write || !timed || !format.isNumber(write.iops) || (perFlush === null && !synchronous)) {
      return [];
    }

    const median = p50 === null || p50 === undefined ? null : timed.latency.percentiles[p50];
    const at99 = p99 === null || p99 === undefined ? null : timed.latency.percentiles[p99];
    const timing = `${format.latency(timed.latency.mean)} on average and ${format.latency(at99)} at p99`;
    const fact = synchronous
      ? `About ${format.count(write.iops)} synchronous writes per second; each took ${timing}.`
      : perFlush === 1
        ? `About ${format.count(write.iops)} synced writes per second; each flush took ${timing}.`
        : `About ${format.count(write.iops / (perFlush ?? 1))} flushes per second, one after every ${perFlush} writes; each took ${timing}.`;

    // tmpfs keeps no data across a power failure anyway, and its run carries a notice saying so.
    const onTmpfs = model.runs[site.run]?.target.fsType === 'tmpfs';
    const isFast = !onTmpfs && format.isNumber(median) && median > 0 && median < fastFlushNs;
    return [
      {
        kind: 'durability',
        severity: isFast ? 'warning' : 'info',
        testId: site.test.id,
        run: site.run,
        scope: scopeOf(site.test, site.group),
        fact,
        meaning: isFast
          ? `Flushes this fast mean that something acknowledged them before the data reached flash: power-loss protection in the drive, or a cache that loses the data on a power failure, such as a virtual disk with a write-back cache or a drive that ignores flushes.`
          : '',
        weight: isFast && format.isNumber(median) ? strengthOf(fastFlushNs / median) : 0,
      },
    ];
  });
}
