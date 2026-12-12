import { describe, expect, it } from 'vitest';
import { loadRunReport, twoRuns } from '../test/fixture';
import { mergeRuns, titleOf } from './view';

describe('mergeRuns', () => {
  it('aligns tests by ID and keeps one result per run', () => {
    // Arrange
    const runs = twoRuns();

    // Act
    const model = mergeRuns(runs, { baselineKey: 'run-0', nameBy: null });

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
    const model = mergeRuns([first, trimmed], { baselineKey: 'run-0', nameBy: null });

    // Assert
    const onlyFirst = model.tests.find((test) => test.id === first.report.tests[0]?.id);
    expect(onlyFirst?.results[0]).not.toBeNull();
    expect(onlyFirst?.results[1]).toBeNull();
  });

  it('orders categories by rank and merges their test lists', () => {
    // Arrange
    const runs = twoRuns();

    // Act
    const model = mergeRuns(runs, { baselineKey: 'run-0', nameBy: null });

    // Assert
    const ranks = model.categories.map((category) => category.rank);
    expect(ranks).toEqual([...ranks].sort((a, b) => a - b));
    expect(model.categories.flatMap((category) => category.tests)).toHaveLength(model.tests.length);
  });

  it('compares with the chosen baseline, or the first run for an unknown key', () => {
    // Arrange
    const runs = twoRuns();

    // Act
    const chosen = mergeRuns(runs, { baselineKey: 'run-1', nameBy: null });
    const unknown = mergeRuns(runs, { baselineKey: 'run-9', nameBy: null });

    // Assert
    expect(chosen.comparison.baseline).toBe(1);
    expect(unknown.comparison.baseline).toBe(0);
    expect(chosen.comparison.entries.flatMap((entry) => entry.ratios)).toEqual(
      chosen.comparison.entries.flatMap(() => [1, 1]),
    );
  });

  it('names runs by their names unless an attribute is chosen', () => {
    // Arrange
    const [first, second] = twoRuns();
    if (!first || !second) {
      throw new Error('fixture lacks runs');
    }
    const other = { ...second, report: { ...second.report, run: { ...second.report.run, ioengine: 'io_uring' } } };

    // Act
    const byName = mergeRuns([first, other], { baselineKey: 'run-0', nameBy: null });
    const byEngine = mergeRuns([first, other], { baselineKey: 'run-0', nameBy: 'fact:ioengine' });

    // Assert
    expect(byName.nameOptions).toEqual([{ id: 'fact:ioengine', title: 'I/O engine' }]);
    expect(byName.nameBy).toBeNull();
    expect(byName.runs.map((run) => run.label)).toEqual(['Fixture disk', 'Fixture disk copy']);
    expect(byEngine.nameBy).toBe('fact:ioengine');
    expect(byEngine.runs.map((run) => run.label)).toEqual(['libaio', 'io_uring']);
    expect(byEngine.runs.map((run) => run.name)).toEqual(['Fixture disk', 'Fixture disk copy']);
  });

  it('falls back to the names when the runs do not differ in the chosen attribute', () => {
    // Arrange
    const runs = twoRuns();

    // Act
    const model = mergeRuns(runs, { baselineKey: 'run-0', nameBy: 'fact:ioengine' });

    // Assert
    expect(model.nameOptions).toEqual([]);
    expect(model.nameBy).toBeNull();
    expect(model.runs.map((run) => run.label)).toEqual(['Fixture disk', 'Fixture disk copy']);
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
