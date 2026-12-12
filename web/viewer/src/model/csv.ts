// The comparison as CSV files: every headline per run with its ratio to
// the baseline, and the scores. Values use decimal megabytes per second,
// microseconds and IOPS, like the CSV files diskbench writes.
import type { MetricKind } from './access';
import type { Model } from './view';

type Row = readonly string[];

/** Quotes a field when it holds a comma, a quote or a line break (RFC 4180). */
const field = (value: string): string => (/[",\r\n]/.test(value) ? `"${value.replaceAll('"', '""')}"` : value);

export const csvText = (rows: readonly Row[]): string => rows.map((row) => `${row.map(field).join(',')}\n`).join('');

const fixed = (value: number | null | undefined, scale: number, decimals: number): string =>
  typeof value === 'number' && Number.isFinite(value) ? (value * scale).toFixed(decimals) : '';

const units: Readonly<
  Record<MetricKind, { readonly name: string; readonly scale: number; readonly decimals: number }>
> = {
  bandwidth: { name: 'MB/s', scale: 1e-6, decimals: 3 },
  latency: { name: 'us', scale: 1e-3, decimals: 3 },
  iops: { name: 'IOPS', scale: 1, decimals: 1 },
};

export function comparisonRows(model: Model): Row[] {
  const header = [
    'test_id',
    'title',
    'category',
    'group',
    'metric',
    'unit',
    // The downloads name runs by their names, whatever the page shows.
    ...model.runs.flatMap((run) => [run.name, `${run.name} vs baseline`]),
  ];
  const rows = model.comparison.entries.map((entry) => {
    const unit = units[entry.metricKind];
    return [
      entry.testId,
      entry.title,
      entry.category,
      entry.group,
      entry.metric,
      unit.name,
      ...model.runs.flatMap((_, run) => [
        fixed(entry.values[run]?.value, unit.scale, unit.decimals),
        fixed(entry.ratios[run], 1, 4),
      ]),
    ];
  });
  return [header, ...rows];
}

export function scoreRows(model: Model): Row[] {
  const rows = model.comparison.scores.flatMap((score, run) => {
    const name = model.runs[run]?.name ?? '';
    return [
      [name, 'overall', fixed(score.overall, 1, 4), String(score.entries)],
      ...score.categories.map((category) => [
        name,
        category.category,
        fixed(category.score, 1, 4),
        String(category.entries),
      ]),
    ];
  });
  return [['run', 'category', 'score_vs_baseline', 'entries'], ...rows];
}

/** Offers text as a file download; works on pages opened from disk too. */
export function download(fileName: string, text: string): void {
  const url = URL.createObjectURL(new Blob([text], { type: 'text/csv;charset=utf-8' }));
  const anchor = document.createElement('a');
  anchor.href = url;
  anchor.download = fileName;
  anchor.click();
  URL.revokeObjectURL(url);
}
