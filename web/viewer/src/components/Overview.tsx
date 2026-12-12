// The overview: notices, one tile per category of a single run, the
// scores of a comparison, and dot plots of every headline number. The run
// cards of the sidebar show how each run stands against the baseline.
import Download from '@lucide/solid/icons/download';
import type { ECElementEvent } from 'echarts';
import { For, Show } from 'solid-js';
import { Chart } from '../charts/Chart';
import { comparableEntries, headlineOption, relativeOption } from '../charts/overview';
import { coordinate } from '../charts/parts';
import * as format from '../format';
import { entryLabel, type MetricKind, metricText, type RunIndex, scoredEntries } from '../model/access';
import type { EntryModel } from '../model/compare';
import { comparisonRows, csvText, download, scoreRows } from '../model/csv';
import { withinVariation } from '../model/readings/variation';
import { useReport } from '../state';
import { Notice, RunCell, TestLink, useGoToTest } from './common';
import { RunWarnings } from './Readings';
import { iconSize } from './ui';

function RunNotices() {
  const report = useReport();
  const prefix = (label: string) => (report.isComparison ? `${label}: ` : '');
  return (
    <For each={report.model.runs}>
      {(run, index) => (
        <>
          <For each={run.notes}>{(note) => <Notice kind="warning" title={prefix(run.label) + note} />}</For>
          <RunWarnings run={index() as RunIndex} />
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
    <div class="mt-3 grid grid-cols-[repeat(auto-fill,minmax(200px,1fr))] gap-3">
      <For each={firstPerCategory()}>
        {(entry) => (
          <TestLink
            testId={entry.testId}
            class="block min-w-0 rounded-xl border border-solid border-edge bg-surface px-4 py-3.5 text-left text-inherit no-underline hover:bg-wash"
          >
            <div class="text-[0.9em] text-ink-2">{categoryTitle(entry.category)}</div>
            <div class="mt-1 text-[1.6rem] font-semibold leading-[1.2] wrap-anywhere">
              {metricText(entry.metricKind, entry.values[0]?.value)}
            </div>
            <div class="mt-0.5 text-[0.88em] text-ink-2">
              {entryLabel(entry)} ({entry.metric})
            </div>
          </TestLink>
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
      <table class="data-table">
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
    <p class="mt-3.5 flex items-center gap-2">
      <span class="text-ink-2">Download</span>
      <button
        type="button"
        class="toolbar-button"
        onClick={() => download('comparison.csv', csvText(comparisonRows(report.model)))}
      >
        <Download size={iconSize} aria-hidden="true" />
        comparison.csv
      </button>
      <button
        type="button"
        class="toolbar-button"
        onClick={() => download('scores.csv', csvText(scoreRows(report.model)))}
      >
        <Download size={iconSize} aria-hidden="true" />
        scores.csv
      </button>
    </p>
  );
}

/** Goes to the test of the dot under the pointer. */
const goToRow = (entries: readonly EntryModel[], goToTest: (testId: string) => void) => (params: ECElementEvent) => {
  const row = coordinate(params as Parameters<typeof coordinate>[0], 1);
  const testId = row === undefined ? undefined : entries[row]?.testId;
  if (testId) {
    goToTest(testId);
  }
};

function RelativeChart() {
  const report = useReport();
  const goToTest = useGoToTest();
  const entries = comparableEntries(scoredEntries(report.model), report.baseline);
  const labels = entries.map(entryLabel);
  const isWithinVariation = (entry: EntryModel, run: RunIndex) => withinVariation(report.model, entry, run) !== null;
  const anyWithinVariation = () =>
    entries.some((entry) =>
      report.visibleRuns().some((run) => run !== report.baseline && isWithinVariation(entry, run)),
    );
  return (
    <Show
      when={entries.length > 0}
      fallback={
        <Notice kind="warning" title="No test ran in both the baseline and another run.">
          Scores need tests in common.
        </Notice>
      }
    >
      <div class="chart-grid-single">
        <Chart
          caption="Tests relative to the baseline"
          note={
            anyWithinVariation()
              ? 'one dot per run and test that both ran; a hollow dot differs by less than the runs varied from second to second'
              : 'one dot per run and test that both ran'
          }
          height={Math.max(220, entries.length * 26 + 80)}
          option={relativeOption(report.chartInputs(), entries, labels, report.baseline, isWithinVariation)}
          onPointClick={goToRow(entries, goToTest)}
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
  const goToTest = useGoToTest();
  const entriesOf = (kind: MetricKind) => report.model.comparison.entries.filter((entry) => entry.metricKind === kind);
  return (
    <div class="card">
      <h3>Headline results</h3>
      <p class="card-description">
        Log scales, so tests of very different speed fit on one axis. Hover for exact values, or click a dot to go to
        its test.
      </p>
      <div class="chart-grid-single">
        <For each={headlineKinds.filter((item) => entriesOf(item.kind).length > 0)}>
          {(item) => {
            const entries = entriesOf(item.kind);
            return (
              <Chart
                caption={item.caption}
                note={item.note}
                height={Math.max(160, entries.length * 28 + 48)}
                option={headlineOption(report.chartInputs(), item.kind, entries)}
                onPointClick={goToRow(entries, goToTest)}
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
    <section class="page-section" id="overview">
      <div class="section-head">
        <h2>Overview</h2>
        <p>
          {report.isComparison
            ? "Scores are geometric means of each test's headline number relative to the baseline run; above 100 % is better. Latency tests count lower latency as better."
            : 'Each test reports one headline number, declared in its job file. Click a tile or a point to go to the test.'}
        </p>
      </div>
      <RunNotices />
      <Show when={report.isComparison} fallback={<HighlightTiles />}>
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
