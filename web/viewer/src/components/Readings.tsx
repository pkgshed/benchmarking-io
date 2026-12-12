// The readings in the report: the list on each test card, the conclusion
// after the tests, the warnings about a whole run, and the readings of
// the run details.
import TriangleAlert from '@lucide/solid/icons/triangle-exclamation-point';
import { For, Show } from 'solid-js';
import type { RunIndex } from '../model/access';
import { findingsOf, type Reading, runReadingsOf, runWarningsOf } from '../model/readings';
import type { TestModel } from '../model/view';
import { useReport } from '../state';
import { jumpToTest, Notice } from './common';
import { iconSize } from './ui';

/** The facts of a reading, then what they likely mean, after the run and scope it is about. */
function ReadingText(props: { readonly reading: Reading }) {
  const report = useReport();
  const prefix = () => {
    const { run, scope } = props.reading;
    const runLabel = report.isComparison && run !== null ? report.model.runs[run]?.label : undefined;
    return [runLabel, scope].filter(Boolean).join(' · ');
  };
  return (
    <>
      <Show when={props.reading.severity === 'warning'}>
        <TriangleAlert size={iconSize - 2} class="mr-1 inline align-[-0.15em] text-warning" aria-label="Warning" />
      </Show>
      <Show when={prefix()}>{(text) => <span class="text-ink-1">{text()}: </span>}</Show>
      {props.reading.fact}
      <Show when={props.reading.meaning}>{(meaning) => <span class="text-ink-1"> {meaning()}</span>}</Show>
    </>
  );
}

const focusClass = (report: ReturnType<typeof useReport>, run: RunIndex | null) =>
  run !== null && report.focusedRun() === run ? 'bg-wash' : '';

/** A list of readings, each after the run and scope it is about. */
function ReadingList(props: { readonly readings: readonly Reading[] }) {
  const report = useReport();
  return (
    <ul class="mx-0 mt-2 mb-0 pl-4.5 text-[0.92em] text-ink-2">
      <For each={props.readings}>
        {(reading) => (
          <li class={['mt-1 rounded-sm', focusClass(report, reading.run)]}>
            <ReadingText reading={reading} />
          </li>
        )}
      </For>
    </ul>
  );
}

/** What the numbers of a test likely mean, folded away below its charts like its data table. */
export function TestReadings(props: { readonly test: TestModel }) {
  const report = useReport();
  const readings = () =>
    report.readings.filter(
      (reading) => reading.testId === props.test.id && (reading.run === null || report.isVisible(reading.run)),
    );
  return (
    <Show when={readings().length > 0}>
      <details class="data-view">
        <summary>Readings: what the numbers of this test likely mean</summary>
        <ReadingList readings={readings()} />
      </details>
    </Show>
  );
}

/** What the page knows about whole runs beyond the findings and notices, such as the wear of the drive. */
export function RunReadings() {
  const report = useReport();
  const readings = () => report.visibleRuns().flatMap((run) => runReadingsOf(report.readings, run));
  return (
    <Show when={readings().length > 0}>
      <h4 class="mt-5">Readings</h4>
      <ReadingList readings={readings()} />
    </Show>
  );
}

/** The end of the report: its most notable readings, each with a link to its test. */
export function Conclusion() {
  const report = useReport();
  const findings = () => findingsOf(report.readings, report.isVisible);
  const titleOf = (testId: string) => report.model.tests.find((test) => test.id === testId)?.title || testId;
  return (
    <section class="page-section" id="conclusion">
      <div class="section-head">
        <h2>Conclusion</h2>
        <p>The most notable readings of the tests above.</p>
      </div>
      <div class="card">
        <Show
          when={findings().length > 0}
          fallback={<p class="text-ink-2">No reading stands out. Each test card above lists its readings.</p>}
        >
          <ul class="m-0 grid list-none gap-3 p-0 text-[0.92em] text-ink-2">
            <For each={findings()}>
              {(finding) => (
                <li class={['rounded-sm', focusClass(report, finding.run)]}>
                  <Show when={finding.testId}>
                    {(testId) => (
                      <button
                        type="button"
                        class="block cursor-pointer border-0 bg-transparent p-0 text-left font-semibold text-focus underline"
                        onClick={() => jumpToTest(testId())}
                      >
                        {titleOf(testId())}
                      </button>
                    )}
                  </Show>
                  <ReadingText reading={finding} />
                </li>
              )}
            </For>
          </ul>
        </Show>
      </div>
    </section>
  );
}

/** Warnings that question what all results of a run measure, as notices. */
export function RunWarnings(props: { readonly run: RunIndex }) {
  const report = useReport();
  const prefix = () => (report.isComparison ? `${report.model.runs[props.run]?.label}: ` : '');
  return (
    <For each={runWarningsOf(report.readings, props.run)}>
      {(warning) => (
        <Notice kind="warning" title={prefix() + warning.fact}>
          {warning.meaning}
        </Notice>
      )}
    </For>
  );
}
