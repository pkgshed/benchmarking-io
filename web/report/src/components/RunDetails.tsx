// Where and how each run was measured, and the drive health it recorded.
import { For, Show } from 'solid-js';
import * as format from '../format';
import type { RunIndex } from '../model/access';
import type { HealthModel, RunModel } from '../model/generated';
import type { ViewRun } from '../model/view';
import { useReport } from '../state';
import { Notice, RunCell } from './common';

const describeDisks = (run: RunModel): string =>
  run.target.disks
    .map((disk) =>
      [
        disk.name,
        disk.model,
        disk.firmware && `firmware ${disk.firmware}`,
        disk.transport,
        format.bytes(disk.sizeBytes),
        disk.rotational ? 'rotational' : 'non-rotational',
        disk.scheduler && `scheduler ${disk.scheduler}`,
        disk.writeCache,
        disk.discard ? 'discard' : 'no discard',
      ]
        .filter(Boolean)
        .join(', '),
    )
    .join('; ') || format.missing;

const rows: readonly (readonly [string, (run: RunModel) => string])[] = [
  ['Status', (run) => run.status],
  ['Started', (run) => run.startedAt],
  ['Duration', (run) => format.duration(run.durationS)],
  ['Profile', (run) => `${run.profile.name}, working set ${format.bytes(run.profile.sizeBytes)}`],
  [
    'Runtimes',
    (run) =>
      Object.entries(run.profile.runtimes)
        .map(([name, value]) => `${name} ${value}`)
        .join(', '),
  ],
  ['Ramp and settle', (run) => `ramp ${run.profile.rampTime}, settle ${run.profile.settleTime}`],
  ['I/O engine', (run) => run.ioengine],
  ['Target', (run) => `${run.target.path} (${run.target.kind})`],
  ['Filesystem', (run) => (run.target.fsType ? `${run.target.fsType}, ${run.target.mountOptions}` : format.missing)],
  ['Block device', (run) => run.target.device || 'none resolved'],
  ['Disks', describeDisks],
  ['Host', (run) => run.system.hostname],
  ['Operating system', (run) => `${run.system.os}, kernel ${run.system.kernel}`],
  ['CPU', (run) => `${run.system.cpuModel} (${run.system.cpus} CPUs)`],
  ['Memory', (run) => format.bytes(run.system.memoryBytes)],
  ['fio', (run) => run.system.fioVersion],
];

function DiskHealth(props: { readonly run: ViewRun; readonly disk: HealthModel }) {
  const report = useReport();
  const title = () => `Drive health of ${props.disk.disk}${report.isComparison ? ` (${props.run.label})` : ''}`;
  // Changed values first: those are the ones a run explains.
  const changed = () => props.disk.changes.filter((change) => change.before !== change.after);
  const ordered = () => [...changed(), ...props.disk.changes.filter((change) => change.before === change.after)];
  const delta = (before: number | null, after: number | null) =>
    before === after || before === null || after === null ? '' : String(after - before);
  return (
    <Show
      when={!props.disk.error}
      fallback={
        <Notice kind="warning" title={`${title()}:`}>
          {props.disk.error}
        </Notice>
      }
    >
      <details class="data-view">
        <summary>
          {title()}: {changed().length} of {props.disk.changes.length} smartctl values changed during the run
        </summary>
        <div class="table-scroll">
          <table class="data">
            <thead>
              <tr>
                <th>Attribute</th>
                <th class="number">Before</th>
                <th class="number">After</th>
                <th class="number">Change</th>
              </tr>
            </thead>
            <tbody>
              <For each={ordered()}>
                {(change) => (
                  <tr>
                    <td>{change.name}</td>
                    <td class="number">{String(change.before)}</td>
                    <td class="number">{String(change.after)}</td>
                    <td class="number">{delta(change.before, change.after)}</td>
                  </tr>
                )}
              </For>
            </tbody>
          </table>
        </div>
      </details>
    </Show>
  );
}

export function RunDetails() {
  const report = useReport();
  const runOf = (run: RunIndex): ViewRun | undefined => report.model.runs[run];
  const cell = (run: RunIndex, read: (model: RunModel) => string): string => {
    const model = runOf(run);
    return (model && read(model)) || format.missing;
  };
  return (
    <section class="category" id="run-details">
      <div class="section-head">
        <h2>Run details</h2>
        <p>Where and how each run was measured. Compare runs only when the setup matches what you want to compare.</p>
      </div>
      <div class="card">
        <div class="table-scroll">
          <table class="data">
            <thead>
              <tr>
                <th />
                <For each={report.visibleRuns()}>
                  {(run) => (
                    <th>
                      <RunCell run={run} />
                    </th>
                  )}
                </For>
              </tr>
            </thead>
            <tbody>
              <For each={rows}>
                {([name, read]) => (
                  <tr>
                    <th>{name}</th>
                    <For each={report.visibleRuns()}>{(run) => <td>{cell(run, read)}</td>}</For>
                  </tr>
                )}
              </For>
            </tbody>
          </table>
        </div>
        <For each={report.visibleRuns()}>
          {(run) => (
            <Show when={runOf(run)}>
              {(model) => <For each={model().health}>{(disk) => <DiskHealth run={model()} disk={disk} />}</For>}
            </Show>
          )}
        </For>
      </div>
    </section>
  );
}
