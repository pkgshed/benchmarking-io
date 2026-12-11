// The overview: notices, one tile per category or per run, the scores of
// a comparison, and dot plots of every headline number.
import type { ECElementEvent } from 'echarts';
import { For, Show } from 'solid-js';
import { Chart } from '../charts/Chart';
import { comparableEntries, headlineOption, relativeOption } from '../charts/overview';
import { coordinate } from '../charts/parts';
import * as format from '../format';
import { entryLabel, type MetricKind, metricText, type RunIndex, scoredEntries } from '../model/access';
import type { EntryModel } from '../model/compare';
import { comparisonRows, csvText, download, scoreRows } from '../model/csv';
import { useReport } from '../state';
import { focusHandlers, jumpToTest, Notice, RunCell, Swatch } from './common';

function RunNotices() {
  const report = useReport();
  const prefix = (label: string) => (report.isComparison ? `${label}: ` : '');
  return (
    <For each={report.model.runs}>
      {(run) => (
        <>
          <For each={run.notes}>{(note) => <Notice kind="warning" title={prefix(run.label) + note} />}</For>
          <Show when={run.status !== 'completed'}>
            <Notice kind="warning" title={`${prefix(run.label)}the run is ${run.status}.`}>
              Only finished jobs are reported.
            </Notice>
          </Show>
          <For each={run.failed}>
            {(failed) => (
              <Notice kind="critical" title={`${prefix(run.label)}${failed.id} did not complete.`}>
                {failed.reason}
              </Notice>
            )}
          </For>
          <Show when={run.skipped.length > 0}>
            <Notice kind="warning" title={`${prefix(run.label)}${run.skipped.length} job(s) skipped.`}>
              {run.skipped.map((skipped) => `${skipped.id} (${skipped.reason})`).join('; ')}
            </Notice>
          </Show>
        </>
      )}
    </For>
  );
}

function ScoreTiles() {
  const report = useReport();
  return (
    <div class="tiles">
      <For each={report.visibleRuns()}>
        {(run) => {
          const isBaseline = run === report.baseline;
          const score = report.model.comparison.scores[run];
          const better = !isBaseline && format.isNumber(score?.overall) && score.overall > 1;
          return (
            <div class={['tile', { 'is-focused': report.focusedRun() === run }]} {...focusHandlers(run)}>
              <div class="tile-label">{isBaseline ? 'Baseline' : 'Overall vs baseline'}</div>
              <div class={['tile-value', { 'delta-up': better }]}>
                {isBaseline ? '100%' : format.percent(score?.overall)}
              </div>
              <div class="tile-note">{score?.entries ?? 0} tests compared</div>
              <div class="tile-run">
                <Swatch run={run} />
                {report.model.runs[run]?.label}
              </div>
            </div>
          );
        }}
      </For>
    </div>
  );
}

/** For a single run: the first headline of each category. */
function HighlightTiles() {
  const report = useReport();
  const firstPerCategory = () => {
    const seen = new Set<string>();
    return scoredEntries(report.model).filter((entry) => {
      if (seen.has(entry.category) || !entry.values[0]) {
        return false;
      }
      seen.add(entry.category);
      return true;
    });
  };
  const categoryTitle = (id: string) => report.model.categories.find((category) => category.id === id)?.title ?? id;
  return (
    <div class="tiles">
      <For each={firstPerCategory()}>
        {(entry) => (
          <button type="button" class="tile tile-button" onClick={() => jumpToTest(entry.testId)}>
            <div class="tile-label">{categoryTitle(entry.category)}</div>
            <div class="tile-value">{metricText(entry.metricKind, entry.values[0]?.value)}</div>
            <div class="tile-note">
              {entryLabel(entry)} ({entry.metric})
            </div>
          </button>
        )}
      </For>
    </div>
  );
}

function CategoryScoreTable() {
  const report = useReport();
  const categories = () => {
    const unique = new Map<string, string>();
    for (const score of report.model.comparison.scores) {
      for (const category of score.categories) {
        unique.set(category.category, category.title);
      }
    }
    return [{ id: 'overall', title: 'Overall' }, ...[...unique].map(([id, title]) => ({ id, title }))];
  };
  const scoreOf = (run: RunIndex, category: string) => {
    if (run === report.baseline) {
      return '100%';
    }
    const score = report.model.comparison.scores[run];
    const value =
      category === 'overall' ? score?.overall : score?.categories.find((item) => item.category === category)?.score;
    return format.percent(value);
  };
  return (
    <div class="table-scroll">
      <h3>Scores by category</h3>
      <table class="data">
        <thead>
          <tr>
            <th>Category</th>
            <For each={report.visibleRuns()}>
              {(run) => (
                <th class="number">
                  <RunCell run={run} />
                </th>
              )}
            </For>
          </tr>
        </thead>
        <tbody>
          <For each={categories()}>
            {(category) => (
              <tr>
                <td>{category.title}</td>
                <For each={report.visibleRuns()}>{(run) => <td class="number">{scoreOf(run, category.id)}</td>}</For>
              </tr>
            )}
          </For>
        </tbody>
      </table>
    </div>
  );
}

/** The comparison as CSV files, computed here like everything above. */
function ComparisonDownloads() {
  const report = useReport();
  return (
    <p class="downloads">
      <span class="control-label">Download</span>
      <button type="button" onClick={() => download('comparison.csv', csvText(comparisonRows(report.model)))}>
        comparison.csv
      </button>
      <button type="button" onClick={() => download('scores.csv', csvText(scoreRows(report.model)))}>
        scores.csv
      </button>
    </p>
  );
}

/** Jumps to the test of the dot under the pointer. */
const jumpToRow = (entries: readonly EntryModel[]) => (params: ECElementEvent) => {
  const row = coordinate(params as Parameters<typeof coordinate>[0], 1);
  const testId = row === undefined ? undefined : entries[row]?.testId;
  if (testId) {
    jumpToTest(testId);
  }
};

function RelativeChart() {
  const report = useReport();
  const entries = comparableEntries(scoredEntries(report.model), report.baseline);
  const labels = entries.map(entryLabel);
  return (
    <Show
      when={entries.length > 0}
      fallback={
        <Notice kind="warning" title="No test ran in both the baseline and another run.">
          Scores need tests in common.
        </Notice>
      }
    >
      <div class="chart-grid single">
        <Chart
          caption="Tests relative to the baseline"
          note="one dot per run and test that both ran"
          height={Math.max(220, entries.length * 26 + 80)}
          option={relativeOption(report.chartInputs(), entries, labels, report.baseline)}
          onPointClick={jumpToRow(entries)}
        />
      </div>
    </Show>
  );
}

const headlineKinds: readonly { readonly kind: MetricKind; readonly caption: string; readonly note: string }[] = [
  { kind: 'bandwidth', caption: 'Throughput tests', note: 'higher is better' },
  { kind: 'iops', caption: 'IOPS tests', note: 'higher is better' },
  { kind: 'latency', caption: 'Latency tests', note: 'lower is better; percentile as declared by each test' },
];

function HeadlineCharts() {
  const report = useReport();
  const entriesOf = (kind: MetricKind) => report.model.comparison.entries.filter((entry) => entry.metricKind === kind);
  return (
    <div class="card">
      <h3>Headline results</h3>
      <p class="card-description">
        Log scales, so tests of very different speed fit on one axis. Hover for exact values, or click a dot to jump to
        its test.
      </p>
      <div class="chart-grid single">
        <For each={headlineKinds.filter((item) => entriesOf(item.kind).length > 0)}>
          {(item) => {
            const entries = entriesOf(item.kind);
            return (
              <Chart
                caption={item.caption}
                note={item.note}
                height={Math.max(160, entries.length * 28 + 48)}
                option={headlineOption(report.chartInputs(), item.kind, entries)}
                onPointClick={jumpToRow(entries)}
              />
            );
          }}
        </For>
      </div>
    </div>
  );
}

export function Overview() {
  const report = useReport();
  return (
    <section class="category" id="overview">
      <div class="section-head">
        <h2>Overview</h2>
        <p>
          {report.isComparison
            ? "Scores are geometric means of each test's headline number relative to the baseline run; above 100 % is better. Latency tests count lower latency as better."
            : 'Each test reports one headline number, declared in its job file. Click a tile or a point to jump to the test.'}
        </p>
      </div>
      <RunNotices />
      <Show when={report.isComparison} fallback={<HighlightTiles />}>
        <ScoreTiles />
        <div class="card">
          <CategoryScoreTable />
          <RelativeChart />
          <ComparisonDownloads />
        </div>
      </Show>
      <HeadlineCharts />
    </section>
  );
}
