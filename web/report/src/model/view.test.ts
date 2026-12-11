import { describe, expect, it } from 'vitest';
import { loadRunReport, twoRuns } from '../test/fixture';
import { mergeRuns, titleOf } from './view';

describe('mergeRuns', () => {
  it('aligns tests by ID and keeps one result per run', () => {
    // Arrange
    const runs = twoRuns();

    // Act
    const model = mergeRuns(runs, 'run-0');

    // Assert
    const report = loadRunReport();
    expect(model.tests.map((test) => test.id)).toEqual(report.tests.map((test) => test.id));
    expect(model.tests.every((test) => test.results.length === 2 && test.results.every(Boolean))).toBe(true);
    expect(model.runs.map((run) => [run.key, run.slot, run.label])).toEqual([
      ['run-0', 0, 'Fixture disk'],
      ['run-1', 1, 'Fixture disk copy'],
    ]);
  });

  it('keeps a test that only one run has, with a gap for the other', () => {
    // Arrange
    const [first, second] = twoRuns();
    if (!first || !second) {
      throw new Error('fixture lacks runs');
    }
    const trimmed = { ...second, report: { ...second.report, tests: second.report.tests.slice(1) } };

    // Act
    const model = mergeRuns([first, trimmed], 'run-0');

    // Assert
    const onlyFirst = model.tests.find((test) => test.id === first.report.tests[0]?.id);
    expect(onlyFirst?.results[0]).not.toBeNull();
    expect(onlyFirst?.results[1]).toBeNull();
  });

  it('orders categories by rank and merges their test lists', () => {
    // Arrange
    const runs = twoRuns();

    // Act
    const model = mergeRuns(runs, 'run-0');

    // Assert
    const ranks = model.categories.map((category) => category.rank);
    expect(ranks).toEqual([...ranks].sort((a, b) => a - b));
    expect(model.categories.flatMap((category) => category.tests)).toHaveLength(model.tests.length);
  });

  it('compares with the chosen baseline, or the first run for an unknown key', () => {
    // Arrange
    const runs = twoRuns();

    // Act
    const chosen = mergeRuns(runs, 'run-1');
    const unknown = mergeRuns(runs, 'run-9');

    // Assert
    expect(chosen.comparison.baseline).toBe(1);
    expect(unknown.comparison.baseline).toBe(0);
    expect(chosen.comparison.entries.flatMap((entry) => entry.ratios)).toEqual(
      chosen.comparison.entries.flatMap(() => [1, 1]),
    );
  });

  it('names the page by its runs', () => {
    // Arrange
    const run = loadRunReport().run;

    // Act
    const titles = [titleOf([]), titleOf([run]), titleOf([run, run])];

    // Assert
    expect(titles).toEqual(['Disk benchmark viewer', 'Disk benchmark: Fixture disk', 'Disk benchmark comparison']);
  });
});
