import { describe, expect, it } from 'vitest';
import { direction, group, modelOf, runReport, test, timeline, withTemperatures } from '../../test/builders';
import type { ChangeModel } from '../generated';
import { thermalReadings, wearReadings } from './drive';

/** A sequential write with one bandwidth and one temperature per second. */
function heatedRun(temperatures: readonly number[], bandwidth: readonly number[]) {
  const write = direction('write', { timeline: timeline({ bandwidth }) });
  const report = test('sustained/seq-write', 'write.bandwidth', [group('seq-write', [write])]);
  return modelOf(runReport([withTemperatures(report, temperatures)]));
}

const seconds = (count: number, value: number) => Array.from({ length: count }, () => value);

describe('thermalReadings', () => {
  it('reads a drive that slows down once it is hot', () => {
    // Arrange
    const model = heatedRun([...seconds(29, 50), ...seconds(31, 75)], [...seconds(29, 3e9), ...seconds(31, 1.5e9)]);

    // Act
    const [reading] = thermalReadings(model);

    // Assert
    expect(reading).toMatchObject({
      severity: 'notable',
      fact: 'The drive heated up from 50 °C to 75 °C and passed 70 °C after 30s. From then on, throughput ran at 50% of its level before.',
      meaning:
        'Likely thermal throttling: the drive slows down to cool off, so long workloads run at the lower speed unless it gets more airflow.',
    });
  });

  it('reads a drive that runs hot without slowing down as information', () => {
    // Arrange
    const model = heatedRun([...seconds(29, 50), ...seconds(31, 75)], seconds(60, 3e9));

    // Act
    const [reading] = thermalReadings(model);

    // Assert
    expect(reading).toMatchObject({ severity: 'info', meaning: 'The drive ran hot without slowing down.' });
  });

  it.each([
    { name: 'a drive that stays cool', temperatures: seconds(60, 60) },
    { name: 'too few samples', temperatures: seconds(5, 80) },
  ])('stays silent on $name', ({ temperatures }) => {
    // Act
    const readings = thermalReadings(heatedRun(temperatures, seconds(temperatures.length, 3e9)));

    // Assert
    expect(readings).toEqual([]);
  });
});

describe('wearReadings', () => {
  const runWith = (changes: readonly ChangeModel[]) =>
    modelOf(
      runReport([], {
        run: {
          health: [{ disk: 'nvme0n1', model: 'Samsung SSD 980 500GB', firmware: '', error: '', changes: [...changes] }],
        },
      }),
    );
  const written: ChangeModel = { name: 'data_units_written', before: 1_000_000, after: 1_093_750 };
  const worn: ChangeModel = { name: 'percentage_used', before: 3, after: 4 };

  it.each([
    {
      name: 'data written and wear',
      changes: [written, worn],
      fact: 'Samsung SSD 980 500GB counted 48 GB written during the run, and its wear indicator rose from 3% to 4% of its rated life.',
    },
    {
      name: 'data written alone',
      changes: [written, { ...worn, after: 3 }],
      fact: 'Samsung SSD 980 500GB counted 48 GB written during the run.',
    },
    {
      name: 'wear alone',
      changes: [worn],
      fact: 'Samsung SSD 980 500GB: its wear indicator rose from 3% to 4% of its rated life.',
    },
  ])('reads $name', ({ changes, fact }) => {
    // Act
    const [reading] = wearReadings(runWith(changes));

    // Assert
    expect(reading).toMatchObject({ severity: 'info', testId: null, fact });
  });

  it('stays silent when nothing changed', () => {
    // Act
    const readings = wearReadings(
      runWith([
        { ...written, after: written.before },
        { ...worn, after: 3 },
      ]),
    );

    // Assert
    expect(readings).toEqual([]);
  });
});
