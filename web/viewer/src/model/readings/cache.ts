// Readings of the page cache: tests that run the same I/O buffered and
// with O_DIRECT side by side.
import * as format from '../../format';
import { groupThroughput, runIndices, throughputMeasure } from '../access';
import type { Model } from '../view';
import { ioNoun, type Reading, strengthOf, times } from './reading';

// Within this band either way, the page cache makes little difference;
// beyond the larger factor the difference is notable.
const differenceRatio = 1.2;
const notableRatio = 2;

/** How the page cache changes the speed of the same I/O against O_DIRECT. */
export function pageCacheReadings(model: Model): Reading[] {
  return model.tests.flatMap((test) =>
    runIndices(model).flatMap((run): Reading[] => {
      const groups = test.results[run]?.groups ?? [];
      const buffered = groups.find((group) => group.params.direct === '0');
      const direct = groups.find((group) => group.params.direct === '1');
      const measure = throughputMeasure(test);
      const bufferedSpeed = groupThroughput(buffered, measure);
      const directSpeed = groupThroughput(direct, measure);
      if (bufferedSpeed === null || directSpeed === null || bufferedSpeed <= 0 || directSpeed <= 0) {
        return [];
      }

      const ratio = bufferedSpeed / directSpeed;
      const direction = test.metricDirection === 'write' ? 'write' : 'read';
      const noun = ioNoun[direction];
      const speeds = `(${measure.text(bufferedSpeed)} against ${measure.text(directSpeed)})`;
      const meaning =
        ratio >= differenceRatio
          ? direction === 'read'
            ? 'Read-ahead and caching in the kernel pay off for this access pattern.'
            : 'The kernel collects the writes in memory and writes them out later, so this speed is partly the speed of memory.'
          : ratio <= 1 / differenceRatio
            ? 'The page cache costs more than it saves here, for example by copying every block through memory.'
            : 'The page cache makes little difference here.';
      const factor = Math.max(ratio, 1 / ratio);
      return [
        {
          kind: 'page-cache',
          severity: factor >= notableRatio ? 'notable' : 'info',
          testId: test.id,
          run,
          scope: '',
          fact:
            ratio >= 1
              ? `Through the page cache, ${noun} ran ${times(ratio)} as fast as with O_DIRECT ${speeds}.`
              : `Through the page cache, ${noun} ran at ${format.percent(ratio)} of the O_DIRECT speed ${speeds}.`,
          meaning,
          weight: strengthOf(factor),
        },
      ];
    }),
  );
}
