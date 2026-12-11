import { describe, expect, it } from 'vitest';
import { loadFixture } from '../test/fixture';
import { comparisonRows, csvText, scoreRows } from './csv';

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
});
