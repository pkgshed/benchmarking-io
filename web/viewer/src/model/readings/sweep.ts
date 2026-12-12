// Readings of sweeps: where throughput stops growing with the queue
// depth, the job count or the block size, and what the next step costs.
import * as format from '../../format';
import { directionOf, groupOf, groupThroughput, latencyAt, runIndices, type Sweep, throughputMeasure } from '../access';
import type { Model, TestModel } from '../view';
import { percentileIndex, type Reading, strengthOf, times } from './reading';

// A step that reaches this share of the best throughput counts as
// saturated. When the next step makes p99 latency grow by the factor,
// the saturated step is the sweet spot.
const saturatedShare = 0.9;
const latencyCost = 1.5;
// Fewer steps say nothing about a trend.
const minimumSteps = 3;

const stepLabel = (sweep: Sweep, value: string): string => {
  switch (sweep) {
    case 'iodepth':
      return `QD ${value}`;
    case 'numjobs':
      return value === '1' ? '1 job' : `${value} jobs`;
    case 'bs':
      return format.blockSize(value);
  }
};

const largerStep: Readonly<Record<Sweep, string>> = {
  iodepth: 'a deeper queue',
  numjobs: 'more jobs',
  bs: 'larger blocks',
};

const waitingUnits: Readonly<Record<Exclude<Sweep, 'bs'>, string>> = {
  iodepth: 'queued I/Os',
  numjobs: 'jobs',
};

interface Step {
  readonly label: string;
  readonly throughput: number;
  readonly latency: number | null;
}

function stepsOf(model: Model, test: TestModel & { sweep: Sweep }, run: number): Step[] {
  const measure = throughputMeasure(test);
  const p99 = percentileIndex(model.percentiles, 99);
  const latencyDirection = test.metricDirection === 'write' ? 'write' : 'read';
  return test.groups.flatMap((name): Step[] => {
    const group = groupOf(test.results[run] ?? null, name);
    const throughput = groupThroughput(group, measure);
    if (!group || throughput === null || throughput <= 0) {
      return [];
    }
    const latency = p99 === null ? undefined : latencyAt(directionOf(group, latencyDirection), p99);
    return [
      {
        label: stepLabel(test.sweep, group.sweepValue || name),
        throughput,
        latency: format.isNumber(latency) && latency > 0 ? latency : null,
      },
    ];
  });
}

const isSweep = (test: TestModel): test is TestModel & { sweep: Sweep } => test.sweep !== '';

/** Where a sweep stops gaining throughput, and what the next step costs in latency. */
export function saturationReadings(model: Model): Reading[] {
  return model.tests.filter(isSweep).flatMap((test) =>
    runIndices(model).flatMap((run): Reading[] => {
      const steps = stepsOf(model, test, run);
      if (steps.length < minimumSteps) {
        return [];
      }
      const text = throughputMeasure(test).text;
      const best = Math.max(...steps.map((step) => step.throughput));
      const kneeIndex = steps.findIndex((step) => step.throughput >= saturatedShare * best);
      const knee = steps[kneeIndex];
      const next = steps[kneeIndex + 1];
      if (!knee) {
        return [];
      }
      const reading = { kind: 'saturation', testId: test.id, run, scope: '' } as const;

      if (!next) {
        return [
          {
            ...reading,
            severity: 'info',
            fact: `Throughput still rose at the largest step tested, ${knee.label}: ${text(knee.throughput)}.`,
            meaning: `The drive may go further with ${largerStep[test.sweep]}.`,
            weight: 0,
          },
        ];
      }

      if (test.sweep === 'bs') {
        const bestStep = steps.find((step) => step.throughput === best);
        const peaksLater = bestStep !== undefined && bestStep !== knee;
        return [
          {
            ...reading,
            severity: 'info',
            fact:
              `Throughput levels off from ${knee.label} at ${text(knee.throughput)}` +
              (peaksLater ? `, and peaks at ${text(best)} with ${bestStep.label}.` : '.'),
            meaning:
              'Smaller blocks are limited by the number of I/Os per second, larger ones by the bandwidth of the drive.',
            weight: 0,
          },
        ];
      }

      const gain = next.throughput / knee.throughput;
      const latencyGrowth = knee.latency !== null && next.latency !== null ? next.latency / knee.latency : null;
      const isCostly = latencyGrowth !== null && latencyGrowth >= latencyCost;
      return [
        {
          ...reading,
          severity: isCostly ? 'notable' : 'info',
          fact:
            `Throughput reached ${format.percent(saturatedShare)} of its best at ${knee.label} (${text(knee.throughput)}); ` +
            `${next.label} ${gain >= 1 ? `adds ${format.percent(gain - 1)}` : `loses ${format.percent(1 - gain)}`}` +
            (latencyGrowth !== null ? ` while p99 latency grows ${times(latencyGrowth)}.` : '.'),
          meaning: isCostly
            ? `Beyond ${knee.label}, more ${waitingUnits[test.sweep]} mostly wait longer rather than finish sooner, so ${knee.label} is the sweet spot.`
            : '',
          weight: latencyGrowth !== null ? strengthOf(latencyGrowth) : 0,
        },
      ];
    }),
  );
}
