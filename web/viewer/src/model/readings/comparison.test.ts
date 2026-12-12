import { describe, expect, it } from 'vitest';
import { headline, modelOf, runReport } from '../../test/builders';
import { comparisonReadings } from './comparison';

/** Two runs with one IOPS headline per test, for the baseline and the other run. */
function comparison(values: readonly (readonly [string, number, number])[]) {
  const baseline = runReport([], {
    run: { name: 'Baseline run' },
    headlines: values.map(([testId, value]) => headline(testId, 'iops', value)),
  });
  const other = runReport([], {
    run: { name: 'Other run' },
    headlines: values.map(([testId, , value]) => headline(testId, 'iops', value)),
  });
  return modelOf(baseline, other);
}

describe('comparisonReadings', () => {
  it('sums up a mixed result with its largest gain and loss', () => {
    // Arrange
    const model = comparison([
      ['random/a', 100, 130],
      ['random/b', 100, 90],
      ['random/c', 100, 101],
      ['random/d', 100, 150],
    ]);

    // Act
    const [reading] = comparisonReadings(model);

    // Assert
    expect(reading).toMatchObject({
      severity: 'notable',
      run: 1,
      testId: null,
      fact:
        'Did better than Baseline run in 2 of 4 tests, worse in 1 and within 3% in 1; the median difference is +1%. ' +
        'Largest gain: random/d (+50%). Largest loss: random/b (−10%).',
      meaning: 'Neither run does better throughout, so which one fits depends on the workload.',
    });
  });

  it.each([
    { name: 'a clear gain', other: [120, 130, 140, 110], meaning: 'A clear gain across the tests.' },
    { name: 'a clear loss', other: [80, 70, 90, 85], meaning: 'A clear loss across the tests.' },
    {
      name: 'runs that perform alike',
      other: [101, 99, 100, 102],
      meaning: 'The runs perform alike: the differences stay small.',
    },
  ])('reads $name', ({ other, meaning }) => {
    // Arrange
    const model = comparison(other.map((value, index) => [`random/${index}`, 100, value] as const));

    // Act
    const [reading] = comparisonReadings(model);

    // Assert
    expect(reading?.meaning).toBe(meaning);
  });

  it('leaves out outcomes that no test had', () => {
    // Arrange
    const model = comparison([
      ['random/a', 100, 127],
      ['random/b', 100, 94],
    ]);

    // Act
    const [reading] = comparisonReadings(model);

    // Assert
    expect(reading?.fact).toMatch(/^Did better than Baseline run in 1 of 2 tests and worse in 1; /);
  });

  it('stays silent with a single run', () => {
    // Act
    const readings = comparisonReadings(modelOf(runReport([], { headlines: [headline('random/a', 'iops', 100)] })));

    // Assert
    expect(readings).toEqual([]);
  });
});
