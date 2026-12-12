import { describe, expect, it } from 'vitest';
import { loadFixture, twoRuns } from '../test/fixture';
import { comparisonRows, csvText, scoreRows } from './csv';
import { mergeRuns } from './view';

describe('comparison CSV', () => {
  it('quotes fields that hold commas, quotes or line breaks', () => {
    // Arrange
    const rows = [
      ['plain', '4 KiB random read, QD32', 'say "hi"'],
      ['two\nlines', '', 'end'],
    ];

    // Act
    const text = csvText(rows);

    // Assert
    expect(text).toBe('plain,"4 KiB random read, QD32","say ""hi"""\n"two\nlines",,end\n');
  });

  it('lists every headline with a value and a ratio column per run', () => {
    // Arrange
    const model = loadFixture();

    // Act
    const rows = comparisonRows(model);

    // Assert
    expect(rows[0]).toEqual([
      'test_id',
      'title',
      'category',
      'group',
      'metric',
      'unit',
      'Fixture disk',
      'Fixture disk vs baseline',
      'Fixture disk copy',
      'Fixture disk copy vs baseline',
    ]);
    expect(rows).toHaveLength(model.comparison.entries.length + 1);
    const random = rows.find((row) => row[0] === 'random/randread-4k-qd32');
    expect(random?.[5]).toBe('IOPS');
    expect(random?.[7]).toBe('1.0000');
    expect(random?.[6]).toBe(random?.[8]);
  });

  it('lists the overall and category scores of every run', () => {
    // Arrange
    const model = loadFixture();

    // Act
    const rows = scoreRows(model);

    // Assert
    expect(rows[0]).toEqual(['run', 'category', 'score_vs_baseline', 'entries']);
    expect(rows[1]).toEqual(['Fixture disk', 'overall', '1.0000', '6']);
    expect(rows.filter((row) => row[1] === 'overall')).toHaveLength(2);
  });

  it('names runs by their names, whatever the page names them by', () => {
    // Arrange
    const [first, second] = twoRuns();
    if (!first || !second) {
      throw new Error('fixture lacks runs');
    }
    const other = { ...second, report: { ...second.report, run: { ...second.report.run, ioengine: 'io_uring' } } };
    const model = mergeRuns([first, other], { baselineKey: 'run-0', nameBy: 'fact:ioengine' });

    // Act
    const header = comparisonRows(model)[0];
    const scores = scoreRows(model);

    // Assert
    expect(model.runs.map((run) => run.label)).toEqual(['libaio', 'io_uring']);
    expect(header?.slice(6)).toEqual([
      'Fixture disk',
      'Fixture disk vs baseline',
      'Fixture disk copy',
      'Fixture disk copy vs baseline',
    ]);
    expect(scores[1]?.[0]).toBe('Fixture disk');
  });
});
