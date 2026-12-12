// The viewer: the sidebar with the open runs, and beside it a panel with
// the title, the view of the runs and the colophon. The view of the runs
// loads on demand.
import { createEffect, Loading, onSettled, Show } from 'solid-js';
import { completePageLinks } from '../address';
import { DropTarget, EmptyState, LoadErrors } from '../components/Archives';
import { ReportTitle } from '../components/Header';
import { type Section, Sidebar } from '../components/Sidebar';
import type { Model } from '../model/view';
import { LazyRunView } from '../runViewLoader';
import { createReportState, ReportContext, useWorkspace, type Workspace } from '../state';

/** What the numbers of the page mean. The About page names what the page is built from. */
function Colophon() {
  return (
    <footer class="pb-4 text-[0.85em] text-ink-2">
      <p>
        Latencies are fio completion latencies (clat). Throughput uses decimal units: 1 MB/s = 10^6 bytes per second.
      </p>
    </footer>
  );
}

/** One merged view of the loaded runs; rebuilt when runs come or go. */
function ReportView(props: { readonly workspace: Workspace; readonly model: Model }) {
  const state = createReportState(props.workspace, props.model);
  onSettled(() => completePageLinks(state.anchors.cards));
  const sections = (): Section[] =>
    props.model.runs.length === 0
      ? []
      : [
          { id: 'overview', title: 'Overview' },
          ...props.model.categories.map((category) => ({
            id: state.anchors.categories.get(category.id) ?? category.id,
            title: category.title,
          })),
          { id: 'conclusion', title: 'Conclusion' },
          { id: 'run-details', title: 'Run details' },
        ];
  return (
    <ReportContext value={state}>
      <div
        class={[
          'page-frame grid items-start gap-[var(--island-gap)]',
          props.workspace.sidebarCollapsed()
            ? 'grid-cols-[48px_minmax(0,1fr)]'
            : 'grid-cols-[var(--sidebar-width)_minmax(0,1fr)]',
          // A narrow window and a printout show the report alone.
          'max-[900px]:grid-cols-[minmax(0,1fr)] print:grid-cols-[minmax(0,1fr)]',
        ]}
      >
        <Sidebar sections={sections()} />
        <div class="panel">
          <main id="report" class="pb-10">
            <ReportTitle />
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
