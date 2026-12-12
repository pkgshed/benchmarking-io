// The shell of the viewer page: masthead, controls, the place for open
// runs, and the colophon. The view of the runs loads on demand.
import { createEffect, Loading, Show } from 'solid-js';
import { DropTarget, EmptyState, LoadErrors } from './components/Archives';
import { categoryId } from './components/common';
import { Controls, Masthead, type Section } from './components/Header';
import type { RunReport } from './model/generated';
import type { Model } from './model/view';
import { LazyRunView } from './runViewLoader';
import { thirdPartyNoticesId } from './shared/notices';
import { createReportState, createWorkspace, ReportContext, useReport, type Workspace } from './state';

function Colophon() {
  const report = useReport();
  // The build inlines the licences of bundled packages into the page.
  const notices = document.getElementById(thirdPartyNoticesId)?.textContent ?? '';
  return (
    <footer class="colophon">
      <p>
        <Show when={report.model.tools.length > 0}>Data from {report.model.tools.join(', ')}. </Show>
        Latencies are fio completion latencies (clat). Throughput uses decimal units: 1 MB/s = 10^6 bytes per second.
      </p>
      <p>Charts drawn with Apache ECharts, licensed under the Apache License 2.0; interface built with Solid, MIT.</p>
      <Show when={notices}>
        <details class="data-view">
          <summary>Third-party licences</summary>
          <pre class="notices">{notices}</pre>
        </details>
      </Show>
    </footer>
  );
}

/** One merged view of the loaded runs; rebuilt when runs come or go. */
function ReportView(props: { readonly workspace: Workspace; readonly model: Model }) {
  const state = createReportState(props.workspace, props.model);
  const sections = (): Section[] =>
    props.model.runs.length === 0
      ? []
      : [
          { id: 'overview', title: 'Overview' },
          ...props.model.categories.map((category) => ({ id: categoryId(category.id), title: category.title })),
          { id: 'run-details', title: 'Run details' },
        ];
  return (
    <ReportContext value={state}>
      <Masthead />
      <Controls sections={sections()} />
      <main id="report">
        <LoadErrors />
        <Show when={props.model.runs.length > 0} fallback={<EmptyState />}>
          <Loading
            fallback={
              <p class="loading-note" role="status">
                Loading the charts…
              </p>
            }
          >
            <LazyRunView />
          </Loading>
        </Show>
      </main>
      <Colophon />
    </ReportContext>
  );
}

export function App(props: { readonly runs: readonly RunReport[] }) {
  const workspace = createWorkspace(props.runs.map((report) => ({ report, source: 'the test fixture' })));
  createEffect(
    () => workspace.view().title,
    (title) => {
      document.title = title;
    },
  );
  return (
    <>
      <DropTarget workspace={workspace} />
      <Show when={workspace.view()} keyed>
        {(model) => <ReportView workspace={workspace} model={model} />}
      </Show>
    </>
  );
}
