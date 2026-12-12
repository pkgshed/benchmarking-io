// What the viewer is, and what diskbench is built from, with the licence
// notice of each dependency.
import { createEffect, createSignal, For, onSettled, Show } from 'solid-js';
import { PageHeader } from '../components/Header';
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
    <li>
      <details class="dependency">
        <summary>
          <span class="dependency-name">{props.notice.name}</span>
          <Show when={props.notice.version}>
            <span class="dependency-version">{props.notice.version}</span>
          </Show>
          <Show when={props.notice.licence}>
            <span class="dependency-licence">{props.notice.licence}</span>
          </Show>
        </summary>
        <pre class="notices">{props.notice.text}</pre>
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
    <section class="dependencies">
      <h3>{props.title}</h3>
      <p>{props.description}</p>
      <ul>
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
    <div class="card prose">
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
    <>
      <PageHeader title="About" subtitle="The viewer page of diskbench." />
      <main id="about">
        <section class="category">
          <div class="card prose">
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
              </a>
              .
            </p>
          </div>
          <Dependencies />
        </section>
      </main>
    </>
  );
}
