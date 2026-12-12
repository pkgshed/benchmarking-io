// Readings of the drive itself: its temperature during a test, and what
// SMART counted written and worn during a run.
import * as format from '../../format';
import { runIndices, throughputMeasure } from '../access';
import { unscoredCategory } from '../compare';
import type { HealthModel } from '../generated';
import type { Model } from '../view';
import { medianOf, type Reading, strengthOf } from './reading';

// Consumer NVMe drives start to slow down to cool off at about 70 °C.
const hotCelsius = 70;
// Throughput that falls to this share of its level before the drive got
// hot counts as throttled.
const throttledShare = 0.8;
// Fewer samples say nothing about a trend.
const minimumSamples = 10;

const celsius = (value: number): string => `${format.trim(value, 0)} °C`;

/** Tests in which the drive got hot, and whether its throughput fell with the heat. */
export function thermalReadings(model: Model): Reading[] {
  return model.tests
    .filter((test) => test.category !== unscoredCategory)
    .flatMap((test) =>
      runIndices(model).flatMap((run): Reading[] => {
        const result = test.results[run];
        const monitor = result?.monitor;
        const samples = (monitor?.t ?? []).flatMap((time, index) => {
          const temperature = monitor?.temperature[index];
          return format.isNumber(time) && format.isNumber(temperature) && temperature > 0
            ? [{ time, temperature }]
            : [];
        });
        const hot = samples.find((sample) => sample.temperature >= hotCelsius);
        const first = samples[0];
        if (samples.length < minimumSamples || !hot || !first) {
          return [];
        }
        const peak = Math.max(...samples.map((sample) => sample.temperature));

        const measure = throughputMeasure(test);
        const seconds = (result?.groups ?? []).flatMap((group) =>
          group.directions.flatMap((direction) => {
            const timeline = direction.timeline;
            if (!timeline || direction.name === 'sync') {
              return [];
            }
            const values = measure.series(timeline);
            return timeline.t.flatMap((time, index) => {
              const value = values[index];
              return format.isNumber(time) && format.isNumber(value) ? [{ time, value }] : [];
            });
          }),
        );
        const before = medianOf(seconds.filter((second) => second.time < hot.time).map((second) => second.value));
        const after = medianOf(seconds.filter((second) => second.time >= hot.time).map((second) => second.value));
        const share = before !== null && after !== null && before > 0 ? after / before : null;
        const throttled = share !== null && share <= throttledShare;

        return [
          {
            kind: 'thermal',
            severity: throttled ? 'notable' : 'info',
            testId: test.id,
            run,
            scope: '',
            fact:
              `The drive heated up from ${celsius(first.temperature)} to ${celsius(peak)} and passed ${celsius(hotCelsius)} after ${format.duration(hot.time)}.` +
              (share !== null ? ` From then on, throughput ran at ${format.percent(share)} of its level before.` : ''),
            meaning: throttled
              ? 'Likely thermal throttling: the drive slows down to cool off, so long workloads run at the lower speed unless it gets more airflow.'
              : share !== null
                ? 'The drive ran hot without slowing down.'
                : '',
            weight: throttled && share !== null ? strengthOf(1 / share) : 0,
          },
        ];
      }),
    );
}

// NVMe counts data units of 1,000 blocks of 512 bytes. Other counters,
// such as Total_LBAs_Written of SATA drives, use units that differ by
// vendor, so the page leaves them out.
const nvmeDataUnitBytes = 512_000;

const changeOf = (disk: HealthModel, name: string) => disk.changes.find((item) => item.name === name);

/** What SMART counted written during a run, and how far the wear indicator of the drive moved. */
export function wearReadings(model: Model): Reading[] {
  return runIndices(model).flatMap((run) =>
    (model.runs[run]?.health ?? []).flatMap((disk): Reading[] => {
      const drive = disk.model || disk.disk;
      const written = changeOf(disk, 'data_units_written');
      const used = changeOf(disk, 'percentage_used');
      const bytes =
        written && format.isNumber(written.before) && format.isNumber(written.after)
          ? (written.after - written.before) * nvmeDataUnitBytes
          : 0;
      const writtenText = bytes > 0 ? `${drive} counted ${format.decimalBytes(bytes)} written during the run` : null;
      const wearText =
        used && format.isNumber(used.before) && format.isNumber(used.after) && used.after > used.before
          ? `its wear indicator rose from ${used.before}% to ${used.after}% of its rated life`
          : null;
      if (writtenText === null && wearText === null) {
        return [];
      }
      return [
        {
          kind: 'wear',
          severity: 'info',
          testId: null,
          run,
          scope: '',
          fact:
            writtenText && wearText
              ? `${writtenText}, and ${wearText}.`
              : writtenText
                ? `${writtenText}.`
                : `${drive}: ${wearText}.`,
          meaning: wearText
            ? 'A benchmark run uses up part of the life of an SSD, so repeat runs sparingly on a drive that matters.'
            : '',
          weight: 0,
        },
      ];
    }),
  );
}
