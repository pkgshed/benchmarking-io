// The shell of the viewer page: masthead, controls, the place for open
// runs, and the colophon. The view of the runs loads on demand.
import { createEffect, createSignal, Loading, Show } from 'solid-js';
import { DropTarget, EmptyState, LoadErrors } from './components/Archives';
import { categoryId } from './components/common';
import { Controls, Masthead, type Section } from './components/Header';
import type { RunReport } from './model/generated';
import type { Model } from './model/view';
import { LazyRunView } from './runViewLoader';
import { licencesModuleFile } from './shared/notices';
import { createReportState, createWorkspace, ReportContext, useReport, type Workspace } from './state';

/** What the footer knows about the licence texts of the bundled packages. */
type Licences =
  | { readonly state: 'unopened' }
  | { readonly state: 'loading' }
  | { readonly state: 'loaded'; readonly text: string }
  | { readonly state: 'missing' };

/**
 * Loads the licence texts that the build wrote next to the page. They
 * come as a script module: the security policy of the page forbids it to
 * fetch a file, and allows scripts of its own server.
 */
async function loadLicences(): Promise<Licences> {
  const address = new URL(licencesModuleFile, document.baseURI).href;
  try {
    const module = (await import(/* @vite-ignore */ address)) as { readonly default: string };
    return { state: 'loaded', text: module.default };
  } catch {
    // The development server has no build, and so no licence file.
    return { state: 'missing' };
  }
}

function ThirdPartyLicences() {
  const [licences, setLicences] = createSignal<Licences>({ state: 'unopened' });
  const open = () => {
    if (licences().state !== 'unopened') {
      return;
    }
    setLicences({ state: 'loading' });
    void loadLicences().then(setLicences);
  };
  const loadedText = () => {
    const current = licences();
    return current.state === 'loaded' ? current.text : null;
  };
  return (
    <details class="data-view" onToggle={(event) => event.currentTarget.open && open()}>
      <summary>Third-party licences</summary>
      <Show when={licences().state === 'loading'}>
        <p role="status">Loading the licence texts…</p>
      </Show>
      <Show when={licences().state === 'missing'}>
        <p>The licence texts are part of a built viewer page, and this page has none.</p>
      </Show>
      <Show when={loadedText()}>{(text) => <pre class="notices">{text()}</pre>}</Show>
    </details>
  );
}

function Colophon() {
  const report = useReport();
  return (
    <footer class="colophon">
      <p>
        <Show when={report.model.tools.length > 0}>Data from {report.model.tools.join(', ')}. </Show>
        Latencies are fio completion latencies (clat). Throughput uses decimal units: 1 MB/s = 10^6 bytes per second.
      </p>
      <p>Charts drawn with Apache ECharts, licensed under the Apache License 2.0; interface built with Solid, MIT.</p>
      <ThirdPartyLicences />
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
