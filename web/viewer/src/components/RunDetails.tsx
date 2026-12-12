// Where and how each run was measured, the labels its user gave it, and
// the drive health it recorded.
import { createMemo, For, Show } from 'solid-js';
import * as format from '../format';
import type { RunIndex } from '../model/access';
import { type Attribute, attributesOf, differencesAmong, differsAmong, nameInText } from '../model/attributes';
import type { HealthModel } from '../model/generated';
import type { ViewRun } from '../model/view';
import { useReport } from '../state';
import { Notice, RunCell } from './common';
import { RunReadings } from './Readings';

/**
 * One attribute of the runs. A row in which the runs differ carries a
 * sign and words besides its tint, so the tint never carries the
 * meaning alone.
 */
function AttributeRow(props: {
  readonly attribute: Attribute;
  readonly runs: readonly RunIndex[];
  readonly differs: boolean;
}) {
  return (
    <tr class={[{ differs: props.differs }]}>
      <th>
        {props.attribute.title}
        <Show when={props.differs}>
          <span
            class="ml-[0.4em] font-bold"
            role="img"
            aria-label="The runs differ in this row"
            title="The runs differ in this row"
          >
            ≠
          </span>
        </Show>
      </th>
      <For each={props.runs}>
        {(run) => (
          <td>
            {props.attribute.values[run] || format.missing}
            <Show when={props.attribute.stated[run]}>
              {(stated) => <span class="block text-ink-2">label: {stated()}</span>}
            </Show>
          </td>
        )}
      </For>
    </tr>
  );
}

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
          <table class="data-table">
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
  const attributes = attributesOf(report.model.runs);
  const facts = attributes.filter((attribute) => attribute.kind !== 'label');
  const labels = attributes.filter((attribute) => attribute.kind === 'label');
  const differences = createMemo(() => differencesAmong(attributes, report.visibleRuns()));
  const differs = (attribute: Attribute) => differsAmong(attribute, report.visibleRuns());
  return (
    <section class="page-section" id="run-details">
      <div class="section-head">
        <h2>Run details</h2>
        <p>Where and how each run was measured. Compare runs only when the setup matches what you want to compare.</p>
      </div>
      <div class="card">
        <Show when={report.visibleRuns().length > 1}>
          <p class="max-w-[80ch] text-ink-2">
            {differences().length > 0
              ? `The runs differ in: ${differences().map(nameInText).join(', ')}.`
              : 'The runs have the same settings, detected facts and labels.'}
          </p>
        </Show>
        <div class="table-scroll">
          <table class="data-table">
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
              {/* While an attribute names the runs, their names show nowhere else in the report. */}
              <Show when={report.model.nameBy !== null}>
                <tr>
                  <th>Name</th>
                  <For each={report.visibleRuns()}>{(run) => <td>{runOf(run)?.name}</td>}</For>
                </tr>
              </Show>
              <For each={facts}>
                {(attribute) => (
                  <AttributeRow attribute={attribute} runs={report.visibleRuns()} differs={differs(attribute)} />
                )}
              </For>
              <Show when={labels.length > 0}>
                <tr class="group-head">
                  <th colspan={report.visibleRuns().length + 1}>Labels</th>
                </tr>
                <For each={labels}>
                  {(attribute) => (
                    <AttributeRow attribute={attribute} runs={report.visibleRuns()} differs={differs(attribute)} />
                  )}
                </For>
              </Show>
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
        <RunReadings />
      </div>
    </section>
  );
}
