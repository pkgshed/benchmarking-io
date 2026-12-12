// The viewer: the header across the page, and below it the sidebar with
// the open runs next to the view of the runs and the colophon. The view
// of the runs loads on demand.
import { createEffect, Loading, Show } from 'solid-js';
import { DropTarget, EmptyState, LoadErrors } from '../components/Archives';
import { categoryId } from '../components/common';
import { Masthead } from '../components/Header';
import { type Section, Sidebar } from '../components/Sidebar';
import type { Model } from '../model/view';
import { aboutPath } from '../routes';
import { LazyRunView } from '../runViewLoader';
import { createReportState, ReportContext, useReport, useWorkspace, type Workspace } from '../state';

function Colophon() {
  const report = useReport();
  return (
    <footer class="pb-8 text-[0.85em] text-ink-2 [&_p]:mt-1">
      <p>
        <Show when={report.model.tools.length > 0}>Data from {report.model.tools.join(', ')}. </Show>
        Latencies are fio completion latencies (clat). Throughput uses decimal units: 1 MB/s = 10^6 bytes per second.
      </p>
      <p>
        Charts drawn with Apache ECharts, licensed under the Apache License 2.0; interface built with Solid, MIT. The{' '}
        <a href={aboutPath}>About page</a> lists everything that diskbench is built from, with its licences.
      </p>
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
      <div
        class={[
          'mx-auto grid max-w-[var(--page-width)] items-start gap-x-7 px-6 max-[640px]:px-3.5',
          props.workspace.sidebarCollapsed()
            ? 'grid-cols-[40px_minmax(0,1fr)]'
            : 'grid-cols-[var(--sidebar-width)_minmax(0,1fr)]',
          // A narrow window and a printout show the report alone.
          'max-[900px]:grid-cols-[minmax(0,1fr)] print:grid-cols-[minmax(0,1fr)]',
        ]}
      >
        <Sidebar sections={sections()} />
        <div>
          <main id="report" class="pt-2 pb-12">
            <LoadErrors />
            <Show when={props.model.runs.length > 0} fallback={<EmptyState />}>
              <Loading
                fallback={
                  <p class="text-ink-2" role="status">
                    Loading the charts…
                  </p>
                }
              >
                <LazyRunView />
              </Loading>
            </Show>
          </main>
          <Colophon />
        </div>
      </div>
    </ReportContext>
  );
}

export function Viewer() {
  const workspace = useWorkspace();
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
