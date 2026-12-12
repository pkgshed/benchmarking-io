import { describe, expect, it } from 'vitest';
import { measures, type RunIndex, sweepLabels } from '../model/access';
import { findTest, inputsFor, loadFixture } from '../test/fixture';
import { distributionOption } from './distribution';
import { comparableEntries, headlineOption, relativeOption } from './overview';
import { latencyAxis, runOfSeriesId, runSeriesId } from './parts';
import { sweepThroughputOption } from './sweep';
import { latencyTimelineOption, timeAxisOf } from './timeline';

const first = 0 as RunIndex;
const second = 1 as RunIndex;

type SeriesList = readonly { readonly id?: unknown; readonly itemStyle?: { readonly color?: unknown } }[];
const seriesOf = (option: { readonly series?: unknown }): SeriesList => option.series as SeriesList;

describe('chart builders', () => {
  it('draw one series per visible run, coloured by run', () => {
    // Arrange
    const model = loadFixture();
    const test = findTest(model, 'scaling/qd-randread-4k');
    const context = { test, sweep: 'iodepth' as const, labels: sweepLabels(test), measure: measures.iops };

    // Act
    const both = sweepThroughputOption(inputsFor(model), context);
    const secondOnly = sweepThroughputOption(inputsFor(model, [second]), context);

    // Assert
    expect(seriesOf(both).map((series) => series.id)).toEqual(['run-0', 'run-1']);
    expect(seriesOf(secondOnly).map((series) => series.id)).toEqual(['run-1']);
    expect(seriesOf(secondOnly)[0]?.itemStyle?.color).toBe(seriesOf(both)[1]?.itemStyle?.color);
  });

  it('mark the selected percentile on distributions', () => {
    // Arrange
    const model = loadFixture();
    const test = findTest(model, 'random/randread-4k-qd32');

    // Act
    const option = distributionOption(inputsFor(model), test, 'randread-4k', 'read');

    // Assert
    const markLine = (seriesOf(option)[0] as { markLine?: { data?: { xAxis?: number }[] } }).markLine;
    expect(markLine?.data?.[0]?.xAxis).toBeCloseTo(100, 6);
  });

  it('plot only headline values above zero', () => {
    // Arrange
    const model = loadFixture();
    const entries = model.comparison.entries.filter((entry) => entry.metricKind === 'iops');

    // Act
    const option = headlineOption(inputsFor(model), 'iops', entries);

    // Assert
    const data = (seriesOf(option)[0] as { data?: unknown[] }).data ?? [];
    expect(data).toHaveLength(entries.filter((entry) => (entry.values[first]?.value ?? 0) > 0).length);
  });

  it('compare only entries the baseline shares with another run', () => {
    // Arrange
    const model = loadFixture();

    // Act
    const entries = comparableEntries(model.comparison.entries, first);

    // Assert
    expect(entries.length).toBeGreaterThan(0);
    expect(entries.every((entry) => entry.ratios[second] !== null)).toBe(true);
  });

  it('give timelines of one test the same time axis', () => {
    // Arrange
    const model = loadFixture();
    const test = findTest(model, 'mixed/read-under-seq-write');
    const axis = timeAxisOf(test);

    // Act
    const reader = latencyTimelineOption(inputsFor(model), test, 'reader', 'read', axis);
    const writer = latencyTimelineOption(inputsFor(model), test, 'writer', 'write', axis);

    // Assert
    expect(reader.xAxis).toEqual(writer.xAxis);
    expect((reader.xAxis as { max?: number }).max).toBe(axis.end);
  });
});

describe('relativeOption', () => {
  it('draws a difference within the variation of the runs as a hollow dot', () => {
    // Arrange
    const model = loadFixture();
    const entries = comparableEntries(model.comparison.entries, first);
    const labels = entries.map((entry) => entry.title);
    const [firstEntry] = entries;

    // Act
    const option = relativeOption(inputsFor(model), entries, labels, first, (entry) => entry === firstEntry);

    // Assert
    const [series] = option.series as readonly { readonly data: readonly unknown[] }[];
    const [hollow, plain] = series?.data ?? [];
    expect(hollow).toMatchObject({ itemStyle: { color: '#ffffff', borderColor: '#f47230' } });
    expect(Array.isArray(plain)).toBe(true);
  });
});

describe('chart parts', () => {
  it('use a log axis only for latencies that span a decade or more', () => {
    // Arrange
    const inputs = inputsFor(loadFixture());

    // Act
    const narrow = latencyAxis(inputs, [1_000, 2_000, 5_000]);
    const wide = latencyAxis(inputs, [1_000, 30_000, null]);

    // Assert
    expect(narrow.type).toBe('value');
    expect(wide.type).toBe('log');
  });

  it('map runs to series ids and back', () => {
    // Act
    const id = runSeriesId(second);

    // Assert
    expect(runOfSeriesId(id)).toBe(second);
    expect(runOfSeriesId('markLine')).toBeNull();
    expect(runOfSeriesId(undefined)).toBeNull();
  });
});
