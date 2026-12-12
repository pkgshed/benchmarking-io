// What the viewer is, and what diskbench is built from, with the licence
// notice of each dependency.
import ExternalLink from '@lucide/solid/icons/external-link';
import { createEffect, createSignal, For, onSettled, Show } from 'solid-js';
import { PageTitle } from '../components/Header';
import { type Licences, licencesModuleFile, type Notice } from '../shared/notices';

const projectAddress = 'https://github.com/pkgshed/diskbench';

/** What the page knows about the licence data that the build wrote next to it. */
type Loaded =
  | { readonly state: 'loading' }
  | { readonly state: 'loaded'; readonly licences: Licences }
  | { readonly state: 'missing' };

/**
 * Loads the licence data. It comes as a script module: the security
 * policy of the page forbids it to fetch a file, and allows scripts of
 * its own server.
 */
async function loadLicences(): Promise<Loaded> {
  const address = new URL(`/${licencesModuleFile}`, window.location.origin).href;
  try {
    const module = (await import(/* @vite-ignore */ address)) as { readonly default: Licences };
    return { state: 'loaded', licences: module.default };
  } catch {
    // The development server has no build, and so no licence data.
    return { state: 'missing' };
  }
}

/** One dependency. Its notice stays closed until its reader opens it. */
function Dependency(props: { readonly notice: Notice }) {
  return (
    <li class="border-t border-t-solid border-t-grid">
      <details>
        <summary class="flex cursor-pointer flex-wrap items-baseline gap-x-3 gap-y-1 px-0 py-1.5">
          <span class="font-semibold">{props.notice.name}</span>
          <Show when={props.notice.version}>
            <span class="text-ink-2">{props.notice.version}</span>
          </Show>
          <Show when={props.notice.licence}>
            <span class="ml-auto text-ink-2">{props.notice.licence}</span>
          </Show>
        </summary>
        <pre class="max-h-[24rem] overflow-auto whitespace-pre-wrap text-[0.8rem] text-ink-2">{props.notice.text}</pre>
      </details>
    </li>
  );
}

function DependencyList(props: {
  readonly title: string;
  readonly description: string;
  readonly notices: readonly Notice[];
}) {
  return (
    <section class="mt-4">
      <h3>{props.title}</h3>
      <p>{props.description}</p>
      <ul class="mx-0 mt-2 mb-0 list-none p-0">
        <For each={props.notices}>{(notice) => <Dependency notice={notice} />}</For>
      </ul>
    </section>
  );
}

function Dependencies() {
  const [loaded, setLoaded] = createSignal<Loaded>({ state: 'loading' });
  onSettled(() => {
    void loadLicences().then(setLoaded);
  });
  const licences = () => {
    const current = loaded();
    return current.state === 'loaded' ? current.licences : null;
  };
  return (
    <div class="card prose max-w-[960px]">
      <h2>Dependencies</h2>
      <p>diskbench includes the following third-party software. Open an entry to read its licence notice.</p>
      <Show when={loaded().state === 'loading'}>
        <p role="status">Loading the dependencies…</p>
      </Show>
      <Show when={loaded().state === 'missing'}>
        <p>The list is part of a built viewer page, and this page has none.</p>
      </Show>
      <Show when={licences()}>
        {(found) => (
          <>
            <DependencyList
              title="Packages of the viewer page"
              description="The page that you are looking at is built from these packages."
              notices={found().viewerPackages}
            />
            <DependencyList
              title="Go modules of diskbench"
              description="The diskbench program that serves this page is built from these modules."
              notices={found().goModules}
            />
          </>
        )}
      </Show>
    </div>
  );
}

export function About() {
  createEffect(
    () => 'About the disk benchmark viewer',
    (title) => {
      document.title = title;
    },
  );
  return (
    <div class="page-frame">
      <div class="panel">
        <main id="about" class="pb-10">
          <PageTitle title="About" subtitle="The viewer page of diskbench." />
          <section class="page-section">
            <div class="card prose max-w-[960px]">
              <h2>The viewer</h2>
              <p>
                This page shows the run archives that <code>diskbench run</code> writes. It reads an archive in your
                browser, and it sends nothing anywhere: the server that it comes from accepts no data, and the page may
                open no connection.
              </p>
              <p>
                diskbench runs a suite of fio benchmarks against a disk. Its source and its documentation are at{' '}
                <a href={projectAddress} rel="noreferrer">
                  {projectAddress}
                  <ExternalLink size={13} class="ml-0.5 inline align-[-0.1em]" aria-hidden="true" />
                </a>
                .
              </p>
            </div>
            <Dependencies />
          </section>
        </main>
      </div>
    </div>
  );
}
