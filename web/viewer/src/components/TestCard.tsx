// One card per test: its description, tables and charts. The chart set
// follows the shape of the test: a sweep, several groups, or one group.
import { createMemo, For, Show } from 'solid-js';
import { Chart } from '../charts/Chart';
import { distributionOption, groupHeadlineOption } from '../charts/distribution';
import { kneeOption, type SweepContext, sweepLatencyOption, sweepThroughputOption } from '../charts/sweep';
import {
  hasMonitor,
  hasTemperature,
  hasTimeline,
  latencyTimelineOption,
  monitorOption,
  temperature,
  throughputTimelineOption,
  timeAxisOf,
  utilisation,
} from '../charts/timeline';
import * as format from '../format';
import {
  directionOf,
  directionsOf,
  firstGroup,
  groupOf,
  metricName,
  paramsText,
  runIndices,
  sweepAxisName,
  sweepLabels,
  throughputMeasure,
} from '../model/access';
import type { TestModel } from '../model/view';
import { useReport } from '../state';
import { cardId, Notice } from './common';
import { SummaryTable, SweepSummary } from './tables';

function SweepCharts(props: { readonly test: TestModel; readonly sweep: SweepContext['sweep'] }) {
  const report = useReport();
  const context = createMemo(
    (): SweepContext => ({
      test: props.test,
      sweep: props.sweep,
      labels: sweepLabels(props.test),
      measure: throughputMeasure(props.test),
    }),
  );
  const axisName = () => sweepAxisName[context().sweep].toLowerCase();
  const directions = createMemo(() => directionsOf(props.test, (direction) => direction.name !== 'sync'));
  const summed = () => directions().length > 1;
  const group = () => `sweep:${props.test.id}`;
  return (
    <div class="chart-grid">
      <Chart
        caption={`${format.sentence(context().measure.label)} by ${axisName()}`}
        note={summed() ? 'all directions summed' : undefined}
        group={group()}
        option={sweepThroughputOption(report.chartInputs(), context())}
      />
      <For each={directions()}>
        {(direction) => (
          <Chart
            caption={`${format.sentence(direction)} latency by ${axisName()}`}
            note={format.percentile(report.percentile())}
            group={group()}
            option={sweepLatencyOption(report.chartInputs(), context(), direction)}
          />
        )}
      </For>
      <Show when={directions()[0]}>
        {(direction) => (
          <Chart
            caption={`${format.sentence(direction())} latency against ${context().measure.label}`}
            note="each point is one sweep step"
            option={kneeOption(report.chartInputs(), context(), direction(), summed())}
          />
        )}
      </Show>
    </div>
  );
}

function GroupHeadlineChart(props: { readonly test: TestModel }) {
  const report = useReport();
  const entries = report.model.comparison.entries.filter((entry) => entry.testId === props.test.id && entry.group);
  return (
    <Show when={entries.length >= 2 && entries[0]}>
      {(first) => (
        <Chart
          caption={`${metricName(first().metric)} by group`}
          note={first().metricKind === 'latency' ? 'lower is better' : 'higher is better'}
          height={Math.max(150, entries.length * (report.visibleRuns().length * 26 + 20) + 24)}
          option={groupHeadlineOption(report.chartInputs(), entries, first().metricKind)}
        />
      )}
    </Show>
  );
}

function DistributionCharts(props: { readonly test: TestModel }) {
  const report = useReport();
  const pairs = props.test.groups
    .flatMap((group) => directionsOf(props.test).map((direction) => ({ group, direction })))
    .filter(({ group, direction }) =>
      props.test.results.some((result) => directionOf(groupOf(result, group), direction)),
    )
    .slice(0, 6);
  const several = props.test.groups.length > 1;
  return (
    <For each={pairs}>
      {(pair) => (
        <Chart
          caption={`${format.sentence(pair.direction)} latency distribution`}
          note={several ? `${pair.group}, completion latency by percentile` : 'completion latency by percentile'}
          option={distributionOption(report.chartInputs(), props.test, pair.group, pair.direction)}
        />
      )}
    </For>
  );
}

function Timelines(props: { readonly test: TestModel }) {
  const report = useReport();
  const axis = timeAxisOf(props.test);
  const measure = throughputMeasure(props.test);
  const group = `time:${props.test.id}`;
  const several = props.test.groups.length > 1;
  const rows = props.test.groups.flatMap((groupName) =>
    directionsOf(props.test, (direction) => direction.timeline !== null)
      .filter((direction) => hasTimeline(props.test, groupName, direction))
      .map((direction) => ({ groupName, direction })),
  );
  const monitored = hasMonitor(props.test);
  return (
    <Show when={rows.length > 0 || monitored}>
      <h4 class="mt-5">
        Over time
        <span class="caption-note"> · these charts share their pointer and zoom: drag a slider, or Shift + scroll</span>
      </h4>
      <div class="chart-grid-pairs">
        <For each={rows}>
          {(row) => (
            <>
              <Chart
                caption={`${format.sentence(row.direction)} ${measure.label} over time`}
                note={several ? row.groupName : undefined}
                group={group}
                option={throughputTimelineOption(
                  report.chartInputs(),
                  props.test,
                  row.groupName,
                  row.direction,
                  measure,
                  axis,
                )}
              />
              <Chart
                caption={`${format.sentence(row.direction)} latency over time`}
                note={[several ? row.groupName : '', format.percentile(report.percentile())].filter(Boolean).join(', ')}
                group={group}
                option={latencyTimelineOption(report.chartInputs(), props.test, row.groupName, row.direction, axis)}
              />
            </>
          )}
        </For>
        <Show when={monitored}>
          <Chart
            caption="Device utilisation"
            note="share of time with I/O in flight"
            group={group}
            option={monitorOption(report.chartInputs(), props.test, utilisation, axis)}
          />
          <Show when={hasTemperature(props.test)}>
            <Chart
              caption="Drive temperature"
              note="hottest sensor; watch for throttling"
              group={group}
              option={monitorOption(report.chartInputs(), props.test, temperature, axis)}
            />
          </Show>
        </Show>
      </div>
    </Show>
  );
}

/** A plain-language reading of the timeline analysis. */
function AnalysisNotes(props: { readonly test: TestModel }) {
  const report = useReport();
  const allSentences = createMemo(() =>
    runIndices(report.model).flatMap((run) =>
      (props.test.results[run]?.groups ?? []).flatMap((group) =>
        group.directions.flatMap((direction) => {
          const analysis = direction.timeline?.analysis;
          if (!analysis) {
            return [];
          }
          const text = analysis.measure === 'bandwidth' ? format.bandwidth : format.iops;
          const where = [
            report.isComparison ? report.model.runs[run]?.label : undefined,
            props.test.groups.length > 1 ? group.name : undefined,
            direction.name,
          ]
            .filter(Boolean)
            .join(' · ');
          const cliff = analysis.cliff
            ? ` Throughput dropped for good after ${format.duration(analysis.cliff.timeS)}, once ${format.decimalBytes(analysis.cliff.bytesBefore)} had been transferred; for writes this approximates the size of the drive's fast write cache.`
            : ' No lasting drop.';
          return [
            {
              run,
              text:
                `${where}: started at ${text(analysis.initialMedian)} and settled at ${text(analysis.steadyMedian)} (median of the second half). ` +
                `The slowest 1 % of seconds ran at ${format.percent(analysis.consistency)} of that median.${cliff}`,
            },
          ];
        }),
      ),
    ),
  );
  // Filtering the sentences built once keeps each list item's identity.
  const sentences = () => allSentences().filter((sentence) => report.isVisible(sentence.run));
  return (
    <Show when={sentences().length > 0}>
      <div class="mt-2.5 text-[0.92em] text-ink-2">
        <strong>Consistency</strong>
        <ul class="mx-0 mt-1 mb-0 pl-4.5">
          <For each={sentences()}>
            {(sentence) => (
              <li class={['mt-0.5', { 'text-ink-1': report.focusedRun() === sentence.run }]}>{sentence.text}</li>
            )}
          </For>
        </ul>
      </div>
    </Show>
  );
}

export function TestCard(props: { readonly test: TestModel }) {
  const report = useReport();
  const hasData = () => props.test.results.some((result) => result && result.groups.length > 0);
  const params = () => [`Headline ${props.test.metric}`, props.test.sweep ? '' : paramsText(firstGroup(props.test))];
  return (
    <article class="card" id={cardId(props.test.id)}>
      <div class="flex flex-wrap items-baseline justify-between gap-4">
        <h3>{props.test.title || props.test.id}</h3>
        <span class="font-mono text-[0.85em] text-ink-2">{props.test.id}</span>
      </div>
      <Show when={props.test.description}>
        <p class="card-description">{props.test.description}</p>
      </Show>
      <p class="mt-1.5 text-[0.92em] text-ink-2">{params().filter(Boolean).join(' · ')}</p>

      <For
        each={props.test.results.flatMap((result, run) =>
          result && result.status !== 'completed' ? [{ result, run }] : [],
        )}
      >
        {(failure) => (
          <Notice
            kind="critical"
            title={`${report.isComparison ? `${report.model.runs[failure.run]?.label}: ` : ''}${failure.result.status}.`}
          >
            {failure.result.reason}
          </Notice>
        )}
      </For>

      <Show when={hasData()}>
        <Show
          when={props.test.sweep || undefined}
          fallback={
            <>
              <SummaryTable test={props.test} full={false} />
              <div class="chart-grid">
                <GroupHeadlineChart test={props.test} />
                <DistributionCharts test={props.test} />
              </div>
              <Timelines test={props.test} />
              <AnalysisNotes test={props.test} />
            </>
          }
        >
          {(sweep) => (
            <>
              <SweepSummary test={props.test} />
              <SweepCharts test={props.test} sweep={sweep()} />
            </>
          )}
        </Show>
        <details class="data-view">
          <summary>Data table: every group, direction and percentile</summary>
          <SummaryTable test={props.test} full={true} />
        </details>
      </Show>
    </article>
  );
}
