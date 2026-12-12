// The tables of a test card. Every chart has a table twin, so no value
// is reachable through a tooltip only.
import { createMemo, For, Show } from 'solid-js';
import * as format from '../format';
import { groupOf, metricText, type RunIndex, resultOf, runIndices, sweepAxisName, sweepLabels } from '../model/access';
import type { DirectionModel, GroupModel } from '../model/generated';
import type { TestModel } from '../model/view';
import { useReport } from '../state';
import { focusHandlers, RunCell } from './common';

interface Row {
  readonly run: RunIndex;
  readonly label: string;
  readonly group: GroupModel;
  readonly direction: DirectionModel;
}

/**
 * One row per visible run, group and direction. The compact form shows
 * p50 and the selected percentile; the full form shows every percentile.
 */
export function SummaryTable(props: { readonly test: TestModel; readonly full: boolean }) {
  const report = useReport();
  const multipleGroups = () => props.test.groups.length > 1;
  const columns = () => {
    if (props.full) {
      return report.model.percentiles.map((_, index) => index);
    }
    const median = report.model.percentiles.indexOf(50);
    return [...new Set([median, report.percentileIndex()])].filter((index) => index >= 0);
  };
  // Rows are built once for every run and then filtered, so each row
  // keeps its identity, and its DOM, when runs are hidden and shown.
  const allRows = createMemo((): Row[] => {
    const labels = props.test.sweep ? sweepLabels(props.test) : props.test.groups;
    return runIndices(report.model).flatMap((run) =>
      props.test.groups.flatMap((name, index) => {
        const group = groupOf(resultOf(props.test, run), name);
        if (!group) {
          return [];
        }
        return group.directions.map((direction) => ({ run, label: labels[index] ?? name, group, direction }));
      }),
    );
  });
  const rows = () => allRows().filter((row) => report.isVisible(row.run));
  const groupHeading = () => (props.test.sweep ? sweepAxisName[props.test.sweep] : 'Group');
  const selected = (index: number) => index === report.percentileIndex();

  return (
    <div class="table-scroll">
      <table class="data-table">
        <thead>
          <tr>
            <th>Run</th>
            <Show when={multipleGroups()}>
              <th>{groupHeading()}</th>
            </Show>
            <th>Direction</th>
            <th class="number">IOPS</th>
            <th class="number">Throughput</th>
            <th class="number">Mean</th>
            <For each={columns()}>
              {(index) => (
                <th class={['number', { 'is-selected-percentile': selected(index) }]}>
                  {format.percentile(report.model.percentiles[index] ?? 0)}
                </th>
              )}
            </For>
            <th class="number">Max</th>
            <Show when={props.full}>
              <th class="number">Min</th>
              <th class="number">Std dev</th>
              <th class="number">Samples</th>
            </Show>
            <th class="number">CPU usr/sys</th>
          </tr>
        </thead>
        <tbody>
          <For each={rows()}>
            {(row) => {
              const isSync = row.direction.name === 'sync';
              const latency = row.direction.latency;
              return (
                <tr class={{ 'is-focused': report.focusedRun() === row.run }} {...focusHandlers(row.run)}>
                  <td>
                    <RunCell run={row.run} />
                  </td>
                  <Show when={multipleGroups()}>
                    <td>{row.label}</td>
                  </Show>
                  <td>{row.direction.name}</td>
                  <td class="number">{isSync ? format.missing : format.count(row.direction.iops)}</td>
                  <td class="number">{isSync ? format.missing : format.bandwidth(row.direction.bandwidth)}</td>
                  <td class="number">{format.latency(latency.mean)}</td>
                  <For each={columns()}>
                    {(index) => (
                      <td class={['number', { 'is-selected-percentile': selected(index) }]}>
                        {format.latency(latency.percentiles[index])}
                      </td>
                    )}
                  </For>
                  <td class="number">{format.latency(latency.max)}</td>
                  <Show when={props.full}>
                    <td class="number">{format.latency(latency.min)}</td>
                    <td class="number">{format.latency(latency.stdDev)}</td>
                    <td class="number">{format.count(latency.samples)}</td>
                  </Show>
                  <td class="number">
                    {format.trim(row.group.userCpu ?? 0, 1)}% / {format.trim(row.group.systemCpu ?? 0, 1)}%
                  </td>
                </tr>
              );
            }}
          </For>
        </tbody>
      </table>
    </div>
  );
}

/** The best point of a sweep, per run. */
export function SweepSummary(props: { readonly test: TestModel }) {
  const report = useReport();
  const entry = () => report.model.comparison.entries.find((item) => item.testId === props.test.id);
  const axisName = () => (props.test.sweep ? sweepAxisName[props.test.sweep].toLowerCase() : '');
  const at = (value: string) => (props.test.sweep === 'bs' ? format.blockSize(value) : value);
  return (
    <Show when={entry()}>
      {(found) => (
        <div class="table-scroll">
          <table class="data-table">
            <thead>
              <tr>
                <th>Run</th>
                <th class="number">Best {found().metric}</th>
                <th>At {axisName()}</th>
              </tr>
            </thead>
            <tbody>
              <For each={report.visibleRuns().filter((run) => found().values[run])}>
                {(run) => (
                  <tr class={{ 'is-focused': report.focusedRun() === run }} {...focusHandlers(run)}>
                    <td>
                      <RunCell run={run} />
                    </td>
                    <td class="number">{metricText(found().metricKind, found().values[run]?.value)}</td>
                    <td>{at(found().values[run]?.at ?? '')}</td>
                  </tr>
                )}
              </For>
            </tbody>
          </table>
        </div>
      )}
    </Show>
  );
}
