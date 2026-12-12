import { describe, expect, it } from 'vitest';
import { direction, group, headline, modelOf, runReport, test, timeline } from '../../test/builders';
import type { RunIndex } from '../access';
import type { AnalysisModel } from '../generated';
import { comparisonReadings } from './comparison';
import { variationOf, variationReadings, withinVariation } from './variation';

/** A run of one sustained write: its headline, and the steady phase of its analysis. */
function sustainedRun(name: string, value: number, steady: Partial<AnalysisModel> | null) {
  const analysis: AnalysisModel | null = steady && {
    measure: 'bandwidth',
    samples: 180,
    initialMedian: 1000,
    steadyMedian: 1000,
    steadyP1: 900,
    steadyP99: 1100,
    consistency: 0.9,
    cliff: null,
    ...steady,
  };
  const write = direction('write', { bandwidth: value, timeline: { ...timeline({ bandwidth: [value] }), analysis } });
  return runReport([test('sustained/seq-write', 'write.bandwidth', [group('seq-write', [write])])], {
    run: { name },
    headlines: [headline('sustained/seq-write', 'bandwidth', value)],
  });
}

const other = 1 as RunIndex;

describe('variationOf', () => {
  it('measures half the band of the steady phase as a share of its median', () => {
    // Arrange
    const model = modelOf(sustainedRun('Baseline run', 1000, {}), sustainedRun('Other run', 1050, {}));
    const [entry] = model.comparison.entries;

    // Act
    const variation = entry ? variationOf(model, entry, other) : null;

    // Assert
    expect(variation).toBeCloseTo(0.1);
  });
});

describe('variationReadings', () => {
  it('reads a difference smaller than the variation of the runs', () => {
    // Arrange
    const model = modelOf(sustainedRun('Baseline run', 1000, {}), sustainedRun('Other run', 1050, {}));

    // Act
    const readings = variationReadings(model);

    // Assert
    expect(readings).toMatchObject([
      {
        run: other,
        testId: 'sustained/seq-write',
        fact: 'The difference from Baseline run, +5%, is smaller than how much the runs varied from second to second, ±10%.',
        meaning: "A single run of each can't show whether the difference would repeat, so treat it with care.",
      },
    ]);
  });

  it('counts the difference in the comparison summary', () => {
    // Arrange
    const model = modelOf(sustainedRun('Baseline run', 1000, {}), sustainedRun('Other run', 1050, {}));

    // Act
    const [summary] = comparisonReadings(model);

    // Assert
    expect(summary?.fact).toContain(
      '1 of the differences is smaller than how much the runs varied from second to second.',
    );
  });

  it.each([
    { name: 'a difference larger than the variation', value: 1300, steady: {} },
    { name: 'runs too short to analyse', value: 1050, steady: null },
  ])('stays silent on $name', ({ value, steady }) => {
    // Arrange
    const model = modelOf(sustainedRun('Baseline run', 1000, steady), sustainedRun('Other run', value, steady));
    const [entry] = model.comparison.entries;

    // Act
    const readings = variationReadings(model);

    // Assert
    expect(readings).toEqual([]);
    expect(entry ? withinVariation(model, entry, other) : null).toBeNull();
  });
});
